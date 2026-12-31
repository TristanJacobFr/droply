package local

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"uuid"
)

func TestLocalStorageSaveOpenDelete(t *testing.T) {
	t.Chdir(t.TempDir())
	id := uuid.NewV4()
	storage := LocalStorage{}
	if err := storage.Save(context.Background(), id, strings.NewReader("hello droply")); err != nil {
		t.Fatal(err)
	}
	content, size, err := storage.Open(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := io.ReadAll(content)
	closeErr := content.Close()
	if readErr != nil || closeErr != nil || size != int64(len(data)) || string(data) != "hello droply" {
		t.Fatalf("content=%q size=%d readErr=%v closeErr=%v", data, size, readErr, closeErr)
	}
	if err := storage.Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := storage.Open(context.Background(), id); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("open after delete = %v", err)
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestLocalStorageRemovesTemporaryFileOnCopyFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	id := uuid.NewV4()
	copyErr := errors.New("source read failed")
	if err := (LocalStorage{}).Save(context.Background(), id, failingReader{err: copyErr}); !errors.Is(err, copyErr) {
		t.Fatalf("save error = %v", err)
	}
	entries, err := os.ReadDir(filepath.Join("data", "files"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("files left after failed save: %v", entries)
	}
}
