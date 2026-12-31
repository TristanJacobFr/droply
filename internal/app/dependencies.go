package app

import (
	"database/sql"
	"fmt"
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

func open(cfg config.Config) (*dependencies, error) {
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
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
	return &dependencies{
		db:       db,
		files:    files.NewService(sqlite.NewFileRepository(db), local.New(cfg.StoragePath()), files.Policy{MaxUploadBytes: cfg.HTTP.MaxUploadBytes, PendingTTL: cfg.HTTP.TransferTimeout + time.Hour}),
		identity: identity.NewService(sqlite.NewAccountRepository(db), cfg.SessionDuration),
	}, nil
}
