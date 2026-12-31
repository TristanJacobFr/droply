package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func TestOwnerDeletionRevokesAccessAndReleasesCapacity(t *testing.T) {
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
	user("other")
	root := t.TempDir()
	cfg := config.Defaults()
	service := files.NewService(sqlite.NewFileRepository(db), local.New(root), files.Policy{MaxUploadBytes: 100, MaxStorageBytes: 1000, PendingTTL: time.Hour})
	upload := func(ownerID *string) string {
		t.Helper()
		staged, err := service.StageUpload(ctx, "test.txt", strings.NewReader("hello"))
		if err != nil {
			t.Fatal(err)
		}
		id, err := service.CompleteUpload(ctx, staged, ownerID, "1h")
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	owned, anonymous := upload(&owner.ID), upload(nil)
	router := NewRouter(ctx, service, identity.NewService(accounts, sessions, cfg.SessionDuration), nil, cfg.HTTP, cfg.SessionDuration, nil, nil, nil)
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
	endpoint := "/api/v1/files/" + owned
	for _, test := range []struct {
		token, origin, path string
		status              int
	}{
		{"", "", endpoint, 401}, {"other", "", endpoint, 404}, {"owner", "https://evil.test", endpoint, 403},
		{"owner", "", "/api/v1/files/" + anonymous, 404},
	} {
		if got := request(http.MethodDelete, test.path, test.token, test.origin); got.Code != test.status {
			t.Fatalf("delete: %d want %d %s", got.Code, test.status, got.Body)
		}
	}
	for _, token := range []string{"owner", "other", ""} {
		got := request(http.MethodGet, endpoint, token, "")
		var info struct {
			CanDelete bool `json:"canDelete"`
		}
		if err := json.Unmarshal(got.Body.Bytes(), &info); err != nil {
			t.Fatal(err)
		}
		if got.Code != 200 || info.CanDelete != (token == "owner") {
			t.Fatalf("info: %d %s", got.Code, got.Body)
		}
	}
	if got := request(http.MethodDelete, endpoint, "owner", ""); got.Code != 204 {
		t.Fatalf("delete: %d %s", got.Code, got.Body)
	}
	if got := request(http.MethodGet, "/api/v1/download/"+owned, "", ""); got.Code != 404 {
		t.Fatalf("download: %d", got.Code)
	}
	if _, err := os.Stat(filepath.Join(root, owned)); !os.IsNotExist(err) {
		t.Fatalf("deleted content: %v", err)
	}
	var used int64
	if err := db.QueryRow("SELECT bytes FROM storage_usage WHERE id=1").Scan(&used); err != nil || used != 5 {
		t.Fatalf("usage=%d err=%v", used, err)
	}
	if got := request(http.MethodGet, "/api/v1/me/files", "owner", ""); got.Code != 200 || got.Body.String() != "[]" {
		t.Fatalf("listing: %d %s", got.Code, got.Body)
	}
}
