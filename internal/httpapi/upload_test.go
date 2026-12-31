package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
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

func TestStreamingUploadLifecycle(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Defaults()
	cfg.HTTP.MaxUploadBytes = 7
	cfg.HTTP.Upload.Burst = 20
	cfg.HTTP.Global.Burst = 100
	service := files.NewService(sqlite.NewFileRepository(db), local.New(root), files.Policy{MaxUploadBytes: 7, PendingTTL: time.Hour})
	router := NewRouter(ctx, service, identity.NewService(sqlite.NewAccountRepository(db), sqlite.NewSessionRepository(db), cfg.SessionDuration), nil, cfg.HTTP, cfg.SessionDuration, nil, nil, nil)
	upload := func(payload, duration string, durationFirst bool) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if durationFirst {
			if err := writer.WriteField("duration", duration); err != nil {
				t.Fatal(err)
			}
		}
		part, err := writer.CreateFormFile("file", "test.txt")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(payload)); err != nil {
			t.Fatal(err)
		}
		if !durationFirst {
			if err := writer.WriteField("duration", duration); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/api/v1/upload", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	for _, durationFirst := range []bool{false, true} {
		response := upload("payload", "24h", durationFirst)
		if response.Code != http.StatusOK {
			t.Fatalf("upload: %d %s", response.Code, response.Body)
		}
		var result struct {
			ID string `json:"fileId"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		for _, route := range []string{"/api/v1/files/", "/api/v1/download/"} {
			get := httptest.NewRecorder()
			router.ServeHTTP(get, httptest.NewRequest(http.MethodGet, route+result.ID, nil))
			if get.Code != http.StatusOK {
				t.Fatalf("get %s: %d %s", route, get.Code, get.Body)
			}
			if route == "/api/v1/files/" && !strings.Contains(get.Body.String(), `"size":7`) {
				t.Fatalf("metadata: %s", get.Body)
			}
			if route == "/api/v1/download/" && get.Body.String() != "payload" {
				t.Fatalf("download: %s", get.Body)
			}
		}
		if _, err := os.Stat(filepath.Join(root, result.ID)); err != nil {
			t.Fatal(err)
		}
	}
	if response := upload("oversize", "1h", false); response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize: %d %s", response.Code, response.Body)
	}
	if response := upload("payload", "7d", false); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid duration: %d %s", response.Code, response.Body)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM files").Scan(&count); err != nil || count != 2 {
		t.Fatalf("metadata count=%d error=%v", count, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("content count=%d error=%v", len(entries), err)
	}
}
