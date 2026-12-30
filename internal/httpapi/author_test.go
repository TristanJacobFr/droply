package httpapi

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/auth"
	"github.com/TristanJacobFr/DroplyBackend/internal/database"
	"github.com/TristanJacobFr/DroplyBackend/internal/file"
	"github.com/TristanJacobFr/DroplyBackend/internal/repository"
)

type memoryStorage struct {
	files map[uuid.UUID][]byte
}

func (s *memoryStorage) Save(id uuid.UUID, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err == nil {
		s.files[id] = data
	}
	return err
}

func (s *memoryStorage) Open(id uuid.UUID) (io.ReadCloser, int64, error) {
	data, ok := s.files[id]
	if !ok {
		return nil, 0, sql.ErrNoRows
	}
	return io.NopCloser(bytes.NewReader(data)), int64(len(data)), nil
}

func (s *memoryStorage) Delete(id uuid.UUID) error {
	delete(s.files, id)
	return nil
}

func uploadForTest(t *testing.T, router http.Handler, session string) string {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "example.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(part, strings.NewReader("content")); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	if session != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: session})
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("upload status = %d: %s", response.Code, response.Body.String())
	}
	var result struct {
		FileID string `json:"fileId"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result.FileID
}

func fileAuthorForTest(t *testing.T, router http.Handler, id string) string {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/files/"+id, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("file info status = %d: %s", response.Code, response.Body.String())
	}
	var result struct {
		Author string `json:"author"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result.Author
}

func TestFileAuthorFromSession(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	accounts := repository.NewAccountRepository(db)
	account, err := accounts.UpsertIdentity("discord", "provider-user", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	session := "test-session-token"
	hash := sha256.Sum256([]byte(session))
	if err := accounts.CreateSession(account.ID, hex.EncodeToString(hash[:]), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	storage := &memoryStorage{files: make(map[uuid.UUID][]byte)}
	router := NewRouter(file.NewService(repository.NewFileRepository(db), storage), auth.NewService(accounts), nil, false)

	for _, test := range []struct {
		name       string
		session    string
		wantID     *string
		wantAuthor string
	}{
		{name: "connected", session: session, wantID: &account.ID, wantAuthor: "Alice"},
		{name: "anonymous", wantAuthor: "Anonyme"},
		{name: "expired or invalid session", session: "invalid", wantAuthor: "Anonyme"},
	} {
		t.Run(test.name, func(t *testing.T) {
			id := uploadForTest(t, router, test.session)
			var storedID sql.NullString
			if err := db.QueryRow("SELECT author_id FROM files WHERE fileId = ?", id).Scan(&storedID); err != nil {
				t.Fatal(err)
			}
			if test.wantID == nil && storedID.Valid || test.wantID != nil && (!storedID.Valid || storedID.String != *test.wantID) {
				t.Fatalf("stored author ID = %v, want %v", storedID, test.wantID)
			}
			if got := fileAuthorForTest(t, router, id); got != test.wantAuthor {
				t.Fatalf("author = %q, want %q", got, test.wantAuthor)
			}
		})
	}

	if _, err := accounts.UpsertIdentity("discord", "provider-user", "Alice Updated"); err != nil {
		t.Fatal(err)
	}
	var authoredFileID string
	if err := db.QueryRow("SELECT fileId FROM files WHERE author_id = ?", account.ID).Scan(&authoredFileID); err != nil {
		t.Fatal(err)
	}
	if got := fileAuthorForTest(t, router, authoredFileID); got != "Alice Updated" {
		t.Fatalf("updated author = %q", got)
	}
}
