package main

import (
	"log"
	"net/url"
	"os"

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

	if err := httpapi.NewRouter(files, accounts, providers, redirect.Scheme == "https").Run(); err != nil {
		log.Fatal(err)
	}
}
