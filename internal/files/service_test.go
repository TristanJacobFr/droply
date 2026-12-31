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
	pending  func(uuid.UUID, string, time.Time) error
	complete func(uuid.UUID, *string, time.Time, int64, time.Time) error
	expire   func(uuid.UUID, time.Time) (bool, error)
	get      func(uuid.UUID) (Metadata, error)
	list     func(string, time.Time, PageRequest) ([]Summary, error)
	expired  func(time.Time, string, int) ([]uuid.UUID, error)
	remove   func(uuid.UUID, time.Time) (bool, error)
}

func (r testRepository) CreatePending(_ context.Context, id uuid.UUID, name string, deadline time.Time, maxBytes, storageLimit int64) (int64, error) {
	return maxBytes, r.pending(id, name, deadline)
}
func (r testRepository) CompleteUpload(_ context.Context, id uuid.UUID, owner *string, expires time.Time, size int64, now time.Time) error {
	return r.complete(id, owner, expires, size, now)
}
func (r testRepository) ExpirePending(_ context.Context, id uuid.UUID, now time.Time) (bool, error) {
	return r.expire(id, now)
}
func (r testRepository) ClaimDeletion(_ context.Context, id uuid.UUID, ownerID *string, now time.Time) (bool, error) {
	panic("unexpected deletion")
}
func (r testRepository) GetByID(_ context.Context, id uuid.UUID) (Metadata, error) { return r.get(id) }
func (r testRepository) ListByAuthorID(_ context.Context, authorID string, now time.Time, request PageRequest) ([]Summary, error) {
	return r.list(authorID, now, request)
}
func (r testRepository) ListAll(_ context.Context, request PageRequest) ([]AdminFile, error) {
	panic("unexpected administrative listing")
}
func (r testRepository) ListExpired(_ context.Context, cutoff time.Time, after string, limit int) ([]uuid.UUID, error) {
	return r.expired(cutoff, after, limit)
}
func (r testRepository) DeleteExpired(_ context.Context, id uuid.UUID, cutoff time.Time) (bool, error) {
	return r.remove(id, cutoff)
}

type testStorage struct {
	save   func(uuid.UUID, io.Reader) error
	open   func(uuid.UUID) (io.ReadCloser, int64, error)
	delete func(uuid.UUID) error
	stat   func(uuid.UUID) (int64, error)
}

func (s testStorage) Save(_ context.Context, id uuid.UUID, content io.Reader) error {
	return s.save(id, content)
}
func (s testStorage) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, int64, error) {
	return s.open(id)
}
func (s testStorage) Delete(_ context.Context, id uuid.UUID) error        { return s.delete(id) }
func (s testStorage) Stat(_ context.Context, id uuid.UUID) (int64, error) { return s.stat(id) }

var testPolicy = Policy{MaxUploadBytes: 7, PendingTTL: time.Hour}

func TestStageCompleteAndAbort(t *testing.T) {
	ctx := context.Background()
	var id uuid.UUID
	var complete, expired, deleted bool
	repo := testRepository{
		pending: func(got uuid.UUID, name string, deadline time.Time) error {
			id = got
			if name != "report.txt" || !deadline.After(time.Now()) {
				t.Fatalf("invalid pending file")
			}
			return nil
		},
		complete: func(got uuid.UUID, owner *string, expires time.Time, size int64, now time.Time) error {
			if got != id || owner == nil || *owner != "owner" || size != 7 || !expires.Equal(now.Add(time.Hour)) {
				t.Fatalf("invalid completion")
			}
			complete = true
			return nil
		},
		expire: func(got uuid.UUID, _ time.Time) (bool, error) { expired = true; return !complete, nil },
		remove: func(got uuid.UUID, _ time.Time) (bool, error) { return true, nil },
	}
	storage := testStorage{
		save: func(got uuid.UUID, reader io.Reader) error {
			if got != id {
				t.Fatal("wrong content ID")
			}
			_, err := io.Copy(io.Discard, reader)
			return err
		},
		delete: func(got uuid.UUID) error { deleted = true; return nil },
	}
	service := NewService(repo, storage, testPolicy)
	staged, err := service.StageUpload(ctx, "report.txt", strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	owner := "owner"
	if got, err := service.CompleteUpload(ctx, staged, &owner, "1h"); err != nil || got != id {
		t.Fatalf("complete: %v %v", got, err)
	}
	if err := service.AbortUpload(ctx, staged); err != nil || deleted {
		t.Fatalf("aborted completed upload: %v", err)
	}
	complete, expired = false, false
	if _, err := service.StageUpload(ctx, "report.txt", strings.NewReader("too long")); !errors.Is(err, ErrTooLarge) || !expired || !deleted {
		t.Fatalf("oversize: %v expired=%v deleted=%v", err, expired, deleted)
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
	service := NewService(repo, storage, testPolicy)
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
	if _, err := NewService(repo, storage, testPolicy).GetFileByID(context.Background(), id); !errors.Is(err, lookupErr) || openCalls != 1 {
		t.Fatalf("lookup error: err=%v opens=%d", err, openCalls)
	}

	metadata.ExpiresAt = time.Now().Add(time.Hour)
	repo.get = func(uuid.UUID) (Metadata, error) { return metadata, nil }
	openErr := errors.New("file missing")
	storage.open = func(uuid.UUID) (io.ReadCloser, int64, error) { return nil, 0, openErr }
	if _, err := NewService(repo, storage, testPolicy).GetFileByID(context.Background(), id); !errors.Is(err, openErr) {
		t.Fatalf("open error = %v", err)
	}
}

func TestListByAuthorID(t *testing.T) {
	want := []Summary{{ID: uuid.NewV4(), Name: "mine.txt"}}
	before := time.Now()
	repo := testRepository{list: func(authorID string, now time.Time, request PageRequest) ([]Summary, error) {
		if authorID != "account-1" || now.Before(before) || now.After(time.Now()) {
			t.Fatalf("list arguments: author=%q now=%s", authorID, now)
		}
		return want, nil
	}}
	got, err := NewService(repo, testStorage{}, testPolicy).ListByAuthorID(context.Background(), "account-1", PageRequest{})
	if err != nil || len(got.Files) != 1 || got.Files[0] != want[0] {
		t.Fatalf("files=%v err=%v", got, err)
	}

	listErr := errors.New("database unavailable")
	repo.list = func(string, time.Time, PageRequest) ([]Summary, error) { return nil, listErr }
	if _, err := NewService(repo, testStorage{}, testPolicy).ListByAuthorID(context.Background(), "account-1", PageRequest{}); !errors.Is(err, listErr) {
		t.Fatalf("list error = %v", err)
	}
}
