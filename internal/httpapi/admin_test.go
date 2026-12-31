package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/admin"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
)

func TestAdminAccessOverviewAndFileManagement(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}
	accounts, sessions := sqlite.NewAccountRepository(db), sqlite.NewSessionRepository(db)
	user := func(token string) identity.Account {
		t.Helper()
		account, err := accounts.UpsertIdentity(ctx, "discord", token, token)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256([]byte(token))
		if err := sessions.CreateSession(ctx, account.ID, hex.EncodeToString(hash[:]), time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		return account
	}
	owner := user("owner")
	user("operator")
	root := t.TempDir()
	cfg := config.Defaults()
	cfg.HTTP.Global.Burst = 100
	cfg.HTTP.MaxUploadBytes = 10
	cfg.HTTP.MaxStorageBytes = 100
	service := files.NewService(sqlite.NewFileRepository(db), local.New(root), files.Policy{MaxUploadBytes: 10, MaxStorageBytes: 100, PendingTTL: time.Hour})
	upload := func(name string, ownerID *string) string {
		t.Helper()
		staged, err := service.StageUpload(ctx, name, strings.NewReader("hello"))
		if err != nil {
			t.Fatal(err)
		}
		id, err := service.CompleteUpload(ctx, staged, ownerID, "1h")
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	owned := upload("owned.txt", &owner.ID)
	anonymous := upload("anonymous.txt", nil)
	expired := upload("expired.txt", &owner.ID)
	if _, err := db.Exec("UPDATE files SET expiresAt = '2000-01-01 00:00:00.000000000' WHERE fileId = ?", expired); err != nil {
		t.Fatal(err)
	}
	pending, err := service.StageUpload(ctx, "pending.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	overview := admin.NewService(sqlite.NewAdminRepository(db), cfg.HTTP.MaxStorageBytes, cfg.HTTP.MaxUploadBytes)
	counters := &metrics.Counters{}
	router := NewRouter(ctx, service, identity.NewService(accounts, sessions, cfg.SessionDuration), nil, cfg.HTTP, cfg.SessionDuration, db.PingContext, counters, overview)
	request := func(method, path, token, origin string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: token})
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	for _, route := range []struct{ method, path string }{
		{"GET", "/admin"}, {"HEAD", "/admin"}, {"GET", "/api/v1/admin/overview"}, {"GET", "/api/v1/admin/files"}, {"DELETE", "/api/v1/admin/files/" + owned},
	} {
		for _, check := range []struct {
			token  string
			status int
		}{{"", 401}, {"owner", 403}, {"operator", 403}} {
			if got := request(route.method, route.path, check.token, ""); got.Code != check.status {
				t.Fatalf("%s %s: %d want %d", route.method, route.path, got.Code, check.status)
			}
		}
	}
	if got := request("GET", "/admin.html", "", ""); got.Code != 404 {
		t.Fatalf("unprotected template: %d", got.Code)
	}
	if _, err := identity.SetRole(ctx, accounts, "discord", "operator", identity.AccountTypeAdmin); err != nil {
		t.Fatal(err)
	}
	if got := request("GET", "/admin", "operator", ""); got.Code != 200 || !strings.Contains(got.Body.String(), "Tous les fichiers") || got.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("admin page: %d %s", got.Code, got.Body)
	}
	got := request("GET", "/api/v1/admin/overview", "operator", "")
	var stats admin.Overview
	if err := json.Unmarshal(got.Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	if got.Code != 200 || stats.TotalFiles != 4 || stats.ActiveFiles != 2 || stats.ExpiredFiles != 1 || stats.PendingFiles != 1 || stats.Accounts != 2 || stats.Admins != 1 || stats.ActiveSessions != 2 || stats.ReservedBytes != 25 || stats.MaxStorageBytes != 100 {
		t.Fatalf("overview: %d %+v", got.Code, stats)
	}
	found := make(map[string]files.AdminFile)
	cursor := ""
	for i := 0; i < 2; i++ {
		path := "/api/v1/admin/files?limit=2"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		got := request("GET", path, "operator", "")
		var page []files.AdminFile
		if err := json.Unmarshal(got.Body.Bytes(), &page); err != nil || got.Code != 200 {
			t.Fatalf("listing: %d %s", got.Code, got.Body)
		}
		for _, file := range page {
			found[file.ID.String()] = file
		}
		cursor = got.Header().Get("X-Next-Cursor")
		if i == 0 && cursor == "" {
			t.Fatal("missing cursor")
		}
	}
	if len(found) != 4 || cursor != "" || found[owned].OwnerID == nil || *found[owned].OwnerID != owner.ID || found[anonymous].OwnerID != nil || found[expired].State != "expired" || found[expired].Available {
		t.Fatalf("all files: %+v", found)
	}
	var pendingID string
	for id, file := range found {
		if file.State == "pending" {
			pendingID = id
		}
	}
	if pendingID == "" {
		t.Fatal("missing pending upload")
	}
	if got := request("DELETE", "/api/v1/admin/files/"+owned, "operator", "https://evil.test"); got.Code != 403 {
		t.Fatalf("cross origin: %d", got.Code)
	}
	if got := request("DELETE", "/api/v1/admin/files/"+pendingID, "operator", ""); got.Code != 202 {
		t.Fatalf("pending delete: %d %s", got.Code, got.Body)
	}
	if _, err := service.CompleteUpload(ctx, pending, &owner.ID, "1h"); !errors.Is(err, files.ErrUploadExpired) {
		t.Fatalf("cancelled upload completed: %v", err)
	}
	if err := service.AbortUpload(ctx, pending); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{owned, anonymous, expired} {
		if got := request("DELETE", "/api/v1/admin/files/"+id, "operator", ""); got.Code != 204 {
			t.Fatalf("admin delete: %d %s", got.Code, got.Body)
		}
		if got := request("GET", "/api/v1/download/"+id, "", ""); got.Code != 404 {
			t.Fatalf("deleted download: %d", got.Code)
		}
		if _, err := os.Stat(filepath.Join(root, id)); !os.IsNotExist(err) {
			t.Fatalf("content retained: %v", err)
		}
	}
	var usage, count int64
	if err := db.QueryRow("SELECT bytes,(SELECT count(*) FROM files) FROM storage_usage WHERE id=1").Scan(&usage, &count); err != nil || usage != 0 || count != 0 {
		t.Fatalf("usage=%d files=%d err=%v", usage, count, err)
	}
	if _, err := identity.SetRole(ctx, accounts, "discord", "operator", identity.AccountTypeUser); err != nil {
		t.Fatal(err)
	}
	if got := request("GET", "/admin", "operator", ""); got.Code != 403 {
		t.Fatalf("revoked page: %d", got.Code)
	}
	if got := request("GET", "/api/v1/admin/files", "operator", ""); got.Code != 403 {
		t.Fatalf("revoked API: %d", got.Code)
	}
}
