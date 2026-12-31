package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func TestMyFilesOnlyListsCurrentAccountActiveFiles(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}

	accounts := sqlite.NewAccountRepository(db)
	owner, err := accounts.UpsertIdentity(context.Background(), "discord", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := accounts.UpsertIdentity(context.Background(), "discord", "other", "Other")
	if err != nil {
		t.Fatal(err)
	}
	token := "owner-session"
	hash := sha256.Sum256([]byte(token))
	if err := sqlite.NewSessionRepository(db).CreateSession(context.Background(), owner.ID, hex.EncodeToString(hash[:]), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	fileRepo := sqlite.NewFileRepository(db)
	activeID := uuid.NewV4()
	for _, entry := range []struct {
		id      uuid.UUID
		name    string
		ownerID *string
		expires time.Time
	}{
		{activeID, "mine.txt", &owner.ID, time.Now().Add(time.Hour)},
		{uuid.NewV4(), "expired.txt", &owner.ID, time.Now().Add(-time.Hour)},
		{uuid.NewV4(), "other.txt", &other.ID, time.Now().Add(time.Hour)},
		{uuid.NewV4(), "anonymous.txt", nil, time.Now().Add(time.Hour)},
	} {
		if err := createReady(context.Background(), fileRepo, entry.id, entry.name, entry.ownerID, entry.expires); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	router := NewRouter(ctx, files.NewService(fileRepo, local.New(t.TempDir()), files.Policy{MaxUploadBytes: 2 << 30, PendingTTL: time.Hour}), identity.NewService(accounts, sqlite.NewSessionRepository(db), config.Defaults().SessionDuration), nil, config.Defaults().HTTP, config.Defaults().SessionDuration, nil, nil, nil)
	request := func(cookie, query string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me/files"+query, nil)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}

	if response := request("", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d", response.Code)
	}
	if response := request("invalid", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("invalid session status = %d", response.Code)
	}
	response := request(token, "")
	if response.Code != http.StatusOK {
		t.Fatalf("owner status = %d: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("private list can be cached")
	}
	var got []files.Summary
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != activeID || got[0].Name != "mine.txt" {
		t.Fatalf("unexpected files: %+v", got)
	}
	second := uuid.NewV4()
	if err := createReady(ctx, fileRepo, second, "second.txt", &owner.ID, got[0].ExpiresAt); err != nil {
		t.Fatal(err)
	}
	firstPage := request(token, "?limit=1")
	cursor := firstPage.Header().Get("X-Next-Cursor")
	if firstPage.Code != http.StatusOK || cursor == "" {
		t.Fatalf("first page: %d %s", firstPage.Code, firstPage.Body)
	}
	secondPage := request(token, "?limit=1&cursor="+cursor)
	if secondPage.Code != http.StatusOK || secondPage.Header().Get("X-Next-Cursor") != "" {
		t.Fatalf("second page: %d %s", secondPage.Code, secondPage.Body)
	}
	var first, last []files.Summary
	if err := json.Unmarshal(firstPage.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(secondPage.Body.Bytes(), &last); err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || len(last) != 1 || first[0].ID == last[0].ID {
		t.Fatalf("pages: %+v %+v", first, last)
	}
	if response := request(token, "?cursor=invalid"); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid cursor: %d", response.Code)
	}

}

func createReady(ctx context.Context, repo *sqlite.FileRepository, id uuid.UUID, name string, owner *string, expires time.Time) error {
	now := time.Now()
	if _, err := repo.CreatePending(ctx, id, name, now.Add(time.Hour), 2<<30, 0); err != nil {
		return err
	}
	return repo.CompleteUpload(ctx, id, owner, expires, 0, now)
}
