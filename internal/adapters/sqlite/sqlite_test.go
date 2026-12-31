package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"errors"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func TestSQLiteConstraintsAndExpiration(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "droply.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	accounts := NewAccountRepository(db)
	sessions := NewSessionRepository(db)
	files := NewFileRepository(db)
	account, err := accounts.UpsertIdentity(ctx, "discord", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	if err := sessions.CreateSession(ctx, account.ID, "active", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewV4()
	if err := createReady(ctx, files, id, "test", &account.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM accounts WHERE id = ?", account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.AccountBySession(ctx, "active"); !errors.Is(err, identity.ErrInvalidSession) {
		t.Fatalf("session: %v", err)
	}
	var owner *string
	if err := db.QueryRow("SELECT author_id FROM files WHERE fileId = ?", id).Scan(&owner); err != nil || owner != nil {
		t.Fatalf("owner=%v, error=%v", owner, err)
	}
	if err := createReady(ctx, files, uuid.NewV4(), "invalid", &account.ID, time.Now()); err == nil {
		t.Fatal("foreign key accepted missing account")
	}
}

func TestMigrationNormalizesLegacyTimeOffsets(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	// Recreate the state immediately before migration 007.
	if _, err := db.Exec("DROP INDEX files_expiration; DROP INDEX sessions_expiration; DELETE FROM schema_migrations WHERE filename = 'migrations/007_expiration_indexes.sql'"); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewV4()
	expires := time.Date(2026, 12, 31, 14, 0, 0, 0, time.FixedZone("CET", 3600))
	if _, err := db.Exec("INSERT INTO files (fileId, name, expiresAt) VALUES (?, ?, ?)", id, "legacy", expires.String()); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := db.QueryRow("SELECT CAST(expiresAt AS TEXT) FROM files WHERE fileId = ?", id).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw != timestamp(expires) {
		t.Fatalf("timestamp=%q, want %q", raw, timestamp(expires))
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
}

func createReady(ctx context.Context, repo *FileRepository, id uuid.UUID, name string, owner *string, expires time.Time) error {
	now := time.Now()
	if _, err := repo.CreatePending(ctx, id, name, now.Add(time.Hour), 2<<30, 0); err != nil {
		return err
	}
	return repo.CompleteUpload(ctx, id, owner, expires, 0, now)
}

func TestStorageQuotaReservationsAndLegacyBackfill(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := NewFileRepository(db)
	now := time.Now()
	legacy := uuid.NewV4()
	if _, err := db.Exec("INSERT INTO files (fileId, name, expiresAt) VALUES (?, ?, ?)", legacy, "legacy", timestamp(now.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.BackfillLegacySizes(ctx, func(_ context.Context, id uuid.UUID) (int64, error) {
		if id != legacy {
			t.Fatalf("unexpected id %s", id)
		}
		return 3, nil
	}); err != nil {
		t.Fatal(err)
	}
	first, second := uuid.NewV4(), uuid.NewV4()
	if reserved, err := repo.CreatePending(ctx, first, "first", now.Add(time.Hour), 5, 10); err != nil || reserved != 5 {
		t.Fatalf("first: %d %v", reserved, err)
	}
	if reserved, err := repo.CreatePending(ctx, second, "second", now.Add(time.Hour), 5, 10); err != nil || reserved != 2 {
		t.Fatalf("second: %d %v", reserved, err)
	}
	if _, err := repo.CreatePending(ctx, uuid.NewV4(), "full", now.Add(time.Hour), 5, 10); !errors.Is(err, files.ErrQuotaExceeded) {
		t.Fatalf("full: %v", err)
	}
	if err := repo.CompleteUpload(ctx, first, nil, now.Add(time.Hour), 1, now); err != nil {
		t.Fatal(err)
	}
	if claimed, err := repo.ExpirePending(ctx, second, now); err != nil || !claimed {
		t.Fatalf("claim: %v %v", claimed, err)
	}
	if removed, err := repo.DeleteExpired(ctx, second, now); err != nil || !removed {
		t.Fatalf("delete: %v %v", removed, err)
	}
	if claimed, err := repo.ExpirePending(ctx, second, now); err != nil || !claimed {
		t.Fatalf("cleanup of already purged upload: %v %v", claimed, err)
	}
	if claimed, err := repo.ExpirePending(ctx, first, now); err != nil || claimed {
		t.Fatalf("cleanup of ready upload: %v %v", claimed, err)
	}
	var usage int64
	if err := db.QueryRow("SELECT bytes FROM storage_usage WHERE id = 1").Scan(&usage); err != nil || usage != 4 {
		t.Fatalf("usage=%d err=%v", usage, err)
	}
}
