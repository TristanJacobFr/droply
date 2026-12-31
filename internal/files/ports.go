package files

import (
	"context"
	"io"
	"time"
	"uuid"
)

type Repository interface {
	CreatePending(ctx context.Context, id uuid.UUID, name string, deadline time.Time, maxBytes, storageLimit int64) (int64, error)
	CompleteUpload(ctx context.Context, id uuid.UUID, authorID *string, expiresAt time.Time, size int64, now time.Time) error
	ExpirePending(ctx context.Context, id uuid.UUID, now time.Time) (bool, error)
	// ClaimDeletion atomically checks ownership and revokes access. A nil owner
	// denotes administrative access. False means an in-flight upload is scheduled for cleanup.
	ClaimDeletion(ctx context.Context, id uuid.UUID, ownerID *string, now time.Time) (bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (Metadata, error)
	ListByAuthorID(ctx context.Context, authorID string, now time.Time, request PageRequest) ([]Summary, error)
	ListAll(ctx context.Context, request PageRequest) ([]AdminFile, error)
	ListExpired(ctx context.Context, cutoff time.Time, after string, limit int) ([]uuid.UUID, error)
	DeleteExpired(ctx context.Context, id uuid.UUID, cutoff time.Time) (bool, error)
}

type Storage interface {
	// Save publishes content atomically after consuming the reader successfully.
	Save(ctx context.Context, id uuid.UUID, content io.Reader) error
	Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, int64, error)
	Stat(ctx context.Context, id uuid.UUID) (int64, error)
	// Delete is idempotent and removes any incomplete upload for the ID.
	Delete(ctx context.Context, id uuid.UUID) error
}
