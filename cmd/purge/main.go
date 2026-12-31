package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/TristanJacobFr/DroplyBackend/internal/app"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.RunPurge(ctx, cfg); err != nil {
		slog.Error("purge failed", "error", err)
		os.Exit(1)
	}
}
