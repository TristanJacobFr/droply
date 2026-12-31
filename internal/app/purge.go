package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/TristanJacobFr/DroplyBackend/internal/config"
)

func RunPurge(ctx context.Context, cfg config.Config) error {
	deps, err := open(ctx, cfg)
	if err != nil {
		return err
	}
	defer deps.db.Close()
	files, fileErr := deps.files.PurgeExpired(ctx)
	sessions, sessionErr := deps.identity.PurgeExpiredSessions(ctx)
	slog.Info("purge completed", "files_deleted", files, "sessions_deleted", sessions)
	return errors.Join(fileErr, sessionErr)
}
