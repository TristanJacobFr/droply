package files

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"
)

type testRepository struct {
	create  func(uuid.UUID, string, *string, time.Time) error
	get     func(uuid.UUID) (Metadata, error)
	list    func(string, time.Time) ([]Summary, error)
	expired func(time.Time, string, int) ([]uuid.UUID, error)
	remove  func(uuid.UUID, time.Time) (bool, error)
}

func (r testRepository) Create(ctx context.Context, id uuid.UUID, name string, authorID *string, expiresAt time.Time) error {
	return r.create(id, name, authorID, expiresAt)
}
func (r testRepository) GetByID(ctx context.Context, id uuid.UUID) (Metadata, error) {
	return r.get(id)
}
func (r testRepository) ListByAuthorID(ctx context.Context, authorID string, now time.Time) ([]Summary, error) {
	return r.list(authorID, now)
}

func (r testRepository) ListExpired(ctx context.Context, cutoff time.Time, after string, limit int) ([]uuid.UUID, error) {
	return r.expired(cutoff, after, limit)
}
func (r testRepository) DeleteExpired(ctx context.Context, id uuid.UUID, cutoff time.Time) (bool, error) {
	return r.remove(id, cutoff)
}

type testStorage struct {
	save   func(uuid.UUID, io.Reader) error
	open   func(uuid.UUID) (io.ReadCloser, int64, error)
	delete func(uuid.UUID) error
}

func (s testStorage) Save(ctx context.Context, id uuid.UUID, content io.Reader) error {
	return s.save(id, content)
}
func (s testStorage) Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, int64, error) {
	return s.open(id)
}
func (s testStorage) Delete(ctx context.Context, id uuid.UUID) error { return s.delete(id) }

func TestRegisterNewFile(t *testing.T) {
	expires := time.Now().Add(time.Hour)
	author := "account-1"
	var savedID uuid.UUID
	var savedContent string
	var deletedID uuid.UUID
	var deleteCalls int
	storage := testStorage{
		save: func(id uuid.UUID, content io.Reader) error {
			savedID = id
			data, err := io.ReadAll(content)
			savedContent = string(data)
			return err
		},
		delete: func(id uuid.UUID) error {
			deleteCalls++
			deletedID = id
			return nil
		},
	}
	createErr := errors.New("database unavailable")
	var createCalls int
	repo := testRepository{create: func(id uuid.UUID, name string, authorID *string, gotExpires time.Time) error {
		createCalls++
		if id != savedID || name != "report.txt" || authorID == nil || *authorID != author || !gotExpires.Equal(expires) {
			t.Fatalf("incorrect metadata: id=%s name=%q author=%v expires=%s", id, name, authorID, gotExpires)
		}
		return nil
	}}
	service := NewService(repo, storage)
	id, err := service.RegisterNewFile(context.Background(), "report.txt", expires, &author, strings.NewReader("payload"))
	if err != nil || id == uuid.Nil() || id != savedID || savedContent != "payload" || createCalls != 1 || deleteCalls != 0 {
		t.Fatalf("registration: id=%s err=%v saved=%q creates=%d deletes=%d", id, err, savedContent, createCalls, deleteCalls)
	}

	repo.create = func(uuid.UUID, string, *string, time.Time) error { return createErr }
	id, err = NewService(repo, storage).RegisterNewFile(context.Background(), "report.txt", expires, &author, strings.NewReader("again"))
	if id != uuid.Nil() || !errors.Is(err, createErr) || deleteCalls != 1 || deletedID != savedID {
		t.Fatalf("failed registration: id=%s err=%v deletes=%d deletedID=%s", id, err, deleteCalls, deletedID)
	}
}

func TestRegisterNewFileStopsWhenStorageFails(t *testing.T) {
	saveErr := errors.New("disk full")
	storage := testStorage{
		save:   func(uuid.UUID, io.Reader) error { return saveErr },
		delete: func(uuid.UUID) error { t.Fatal("deleted file that was not saved"); return nil },
	}
	repo := testRepository{create: func(uuid.UUID, string, *string, time.Time) error {
		t.Fatal("created metadata despite storage failure")
		return nil
	}}
	id, err := NewService(repo, storage).RegisterNewFile(context.Background(), "file", time.Now(), nil, strings.NewReader("data"))
	if id != uuid.Nil() || !errors.Is(err, saveErr) {
		t.Fatalf("id=%s err=%v", id, err)
	}
}

func TestGetFileByID(t *testing.T) {
	id := uuid.NewV4()
	metadata := Metadata{ID: id, Name: "report.txt", ExpiresAt: time.Now().Add(time.Hour), Author: "Alice"}
	openCalls := 0
	storage := testStorage{open: func(gotID uuid.UUID) (io.ReadCloser, int64, error) {
		openCalls++
		if gotID != id {
			t.Fatalf("opened %s, want %s", gotID, id)
		}
		return io.NopCloser(strings.NewReader("hello")), 5, nil
	}}
	repo := testRepository{get: func(gotID uuid.UUID) (Metadata, error) {
		if gotID != id {
			t.Fatalf("looked up %s, want %s", gotID, id)
		}
		return metadata, nil
	}}
	service := NewService(repo, storage)
	got, err := service.GetFileByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Content.Close()
	data, err := io.ReadAll(got.Content)
	if err != nil || got.Metadata != metadata || got.Size != 5 || string(data) != "hello" || openCalls != 1 {
		t.Fatalf("file=%+v content=%q opens=%d err=%v", got.Metadata, data, openCalls, err)
	}

	metadata.ExpiresAt = time.Now().Add(-time.Second)
	if _, err := service.GetFileByID(context.Background(), id); !errors.Is(err, ErrExpired) || openCalls != 1 {
		t.Fatalf("expired file: err=%v opens=%d", err, openCalls)
	}

	lookupErr := errors.New("database unavailable")
	repo.get = func(uuid.UUID) (Metadata, error) { return Metadata{}, lookupErr }
	if _, err := NewService(repo, storage).GetFileByID(context.Background(), id); !errors.Is(err, lookupErr) || openCalls != 1 {
		t.Fatalf("lookup error: err=%v opens=%d", err, openCalls)
	}

	metadata.ExpiresAt = time.Now().Add(time.Hour)
	repo.get = func(uuid.UUID) (Metadata, error) { return metadata, nil }
	openErr := errors.New("file missing")
	storage.open = func(uuid.UUID) (io.ReadCloser, int64, error) { return nil, 0, openErr }
	if _, err := NewService(repo, storage).GetFileByID(context.Background(), id); !errors.Is(err, openErr) {
		t.Fatalf("open error = %v", err)
	}
}

func TestListByAuthorID(t *testing.T) {
	want := []Summary{{ID: uuid.NewV4(), Name: "mine.txt"}}
	before := time.Now()
	repo := testRepository{list: func(authorID string, now time.Time) ([]Summary, error) {
		if authorID != "account-1" || now.Before(before) || now.After(time.Now()) {
			t.Fatalf("list arguments: author=%q now=%s", authorID, now)
		}
		return want, nil
	}}
	got, err := NewService(repo, testStorage{}).ListByAuthorID(context.Background(), "account-1")
	if err != nil || len(got) != 1 || got[0] != want[0] {
		t.Fatalf("files=%v err=%v", got, err)
	}

	listErr := errors.New("database unavailable")
	repo.list = func(string, time.Time) ([]Summary, error) { return nil, listErr }
	if _, err := NewService(repo, testStorage{}).ListByAuthorID(context.Background(), "account-1"); !errors.Is(err, listErr) {
		t.Fatalf("list error = %v", err)
	}
}
