package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

type dependencies struct {
	db       *sql.DB
	files    *files.Service
	identity *identity.Service
}

func open(ctx context.Context, cfg config.Config) (*dependencies, error) {
	if err := os.MkdirAll(cfg.StoragePath(), 0755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := sqlite.Open(cfg.DatabasePath())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := sqlite.Migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	repo := sqlite.NewFileRepository(db)
	storage := local.New(cfg.StoragePath())
	missing, err := repo.BackfillLegacySizes(ctx, storage.Stat)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("backfill legacy file sizes: %w", err)
	}
	if missing > 0 {
		slog.Warn("legacy files missing content", "count", missing)
	}
	return &dependencies{
		db:       db,
		files:    files.NewService(repo, storage, files.Policy{MaxUploadBytes: cfg.HTTP.MaxUploadBytes, MaxStorageBytes: cfg.HTTP.MaxStorageBytes, PendingTTL: cfg.HTTP.TransferTimeout + time.Hour}),
		identity: identity.NewService(sqlite.NewAccountRepository(db), sqlite.NewSessionRepository(db), cfg.SessionDuration),
	}, nil
}
