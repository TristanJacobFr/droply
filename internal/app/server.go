package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/oauth/discord"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/admin"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
)

func RunServer(ctx context.Context, stopSignals context.CancelFunc, cfg config.Config) error {
	if err := cfg.ValidateServer(); err != nil {
		return err
	}
	deps, err := open(ctx, cfg)
	if err != nil {
		return err
	}
	defer deps.db.Close()
	providers := []identity.Provider{discord.New(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordRedirectURI, cfg.OAuthTimeout)}
	listener, err := net.Listen("tcp", cfg.HTTP.Address)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()
	counters := &metrics.Counters{}
	if cfg.MetricsAddress != "" {
		stopMetrics, err := startMetrics(cfg.MetricsAddress, counters, deps.db)
		if err != nil {
			return err
		}
		defer stopMetrics()
	}
	overview := admin.NewService(sqlite.NewAdminRepository(deps.db), cfg.HTTP.MaxStorageBytes, cfg.HTTP.MaxUploadBytes)
	server := &http.Server{
		Handler:           httpapi.NewRouter(ctx, deps.files, deps.identity, providers, cfg.HTTP, cfg.SessionDuration, deps.db.PingContext, counters, overview),
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.TransferTimeout,
		WriteTimeout:      cfg.HTTP.TransferTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
	slog.Info("HTTP server listening", "address", listener.Addr())
	return serve(ctx, stopSignals, server, listener, cfg.HTTP.ShutdownTimeout)
}

func serve(ctx context.Context, stopSignals context.CancelFunc, server *http.Server, listener net.Listener, shutdownTimeout time.Duration) error {
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- server.Serve(listener)
	}()

	select {
	case err := <-serverDone:
		return err
	case <-ctx.Done():
		// Restore the default signal behavior so a second Ctrl-C can force exit.
		stopSignals()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = server.Close()
	}
	serveErr := <-serverDone
	if shutdownErr != nil {
		return shutdownErr
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
}
