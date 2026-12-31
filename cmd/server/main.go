package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/auth"
	"github.com/TristanJacobFr/DroplyBackend/internal/auth/discord"
	"github.com/TristanJacobFr/DroplyBackend/internal/database"
	"github.com/TristanJacobFr/DroplyBackend/internal/file"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi"
	"github.com/TristanJacobFr/DroplyBackend/internal/repository"
	"github.com/TristanJacobFr/DroplyBackend/internal/storage"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	clientID := os.Getenv("DISCORD_CLIENT_ID")
	clientSecret := os.Getenv("DISCORD_CLIENT_SECRET")
	redirectURL := os.Getenv("DISCORD_REDIRECT_URI")
	redirect, err := url.Parse(redirectURL)
	if clientID == "" || clientSecret == "" || err != nil || redirect.Host == "" || redirect.Path != "/auth/callback/discord/" || (redirect.Scheme != "http" && redirect.Scheme != "https") {
		log.Fatal("Set DISCORD_CLIENT_ID, DISCORD_CLIENT_SECRET and DISCORD_REDIRECT_URI")
	}

	localstorage := new(storage.LocalStorage)
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("Unable to create the data directory: %v", err)
	}
	db, err := database.Open("data/droply.db")

	if err != nil {
		log.Fatal("Unable to start the DB")
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Unable to migrate the DB: %v", err)
	}

	files := file.NewService(repository.NewFileRepository(db), localstorage)
	accounts := auth.NewService(repository.NewAccountRepository(db))
	providers := []auth.Provider{discord.New(clientID, clientSecret, redirectURL)}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Handler:           httpapi.NewRouter(ctx, files, accounts, providers, redirect.Scheme == "https"),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Listening and serving HTTP on %s", listener.Addr())
	if err := serve(ctx, stop, server, listener); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, stopSignals context.CancelFunc, server *http.Server, listener net.Listener) error {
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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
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
