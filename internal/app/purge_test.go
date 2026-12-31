package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
)

func TestPurgeIsRetryableAndRemovesExpiredSessions(t *testing.T) {
	cfg := config.Defaults()
	cfg.DataDir = t.TempDir()
	deps, err := open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer deps.db.Close()
	ctx := context.Background()
	fileRepo := sqlite.NewFileRepository(deps.db)
	storage := local.New(cfg.StoragePath())
	accountRepo := sqlite.NewAccountRepository(deps.db)
	sessionRepo := sqlite.NewSessionRepository(deps.db)
	account, err := accountRepo.UpsertIdentity(ctx, "discord", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	expired, missing, active := uuid.NewV4(), uuid.NewV4(), uuid.NewV4()
	for _, entry := range []struct {
		id       uuid.UUID
		duration time.Duration
		content  bool
	}{
		{expired, -time.Hour, true}, {missing, -time.Hour, false}, {active, time.Hour, true},
	} {
		if err := createReady(ctx, fileRepo, entry.id, "test", &account.ID, time.Now().Add(entry.duration)); err != nil {
			t.Fatal(err)
		}
		if entry.content {
			if err := storage.Save(ctx, entry.id, strings.NewReader("content")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := sessionRepo.CreateSession(ctx, account.ID, "expired", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := sessionRepo.CreateSession(ctx, account.ID, "active", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := RunPurge(ctx, cfg); err != nil {
			t.Fatal(err)
		}
	}
	var files, sessions int
	if err := deps.db.QueryRow("SELECT count(*) FROM files").Scan(&files); err != nil {
		t.Fatal(err)
	}
	if err := deps.db.QueryRow("SELECT count(*) FROM sessions").Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if files != 1 || sessions != 1 {
		t.Fatalf("files=%d sessions=%d", files, sessions)
	}
	if _, err := os.Stat(filepath.Join(cfg.StoragePath(), expired.String())); !os.IsNotExist(err) {
		t.Fatalf("expired content: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.StoragePath(), active.String())); err != nil {
		t.Fatal(err)
	}
}

func createReady(ctx context.Context, repo *sqlite.FileRepository, id uuid.UUID, name string, owner *string, expires time.Time) error {
	now := time.Now()
	if _, err := repo.CreatePending(ctx, id, name, now.Add(time.Hour), 2<<30, 0); err != nil {
		return err
	}
	return repo.CompleteUpload(ctx, id, owner, expires, 0, now)
}
