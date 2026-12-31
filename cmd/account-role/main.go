package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/TristanJacobFr/DroplyBackend/internal/app"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func main() {
	discordID := flag.String("discord-id", "", "Discord user ID of an existing account")
	role := flag.String("role", "", "Role to assign: user or admin")
	flag.Parse()
	if strings.TrimSpace(*discordID) == "" || (*role != "user" && *role != "admin") || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err)
		os.Exit(1)
	}
	account, err := app.SetDiscordRole(context.Background(), cfg, strings.TrimSpace(*discordID), identity.AccountType(*role))
	if err != nil {
		slog.Error("set account role", "error", err)
		os.Exit(1)
	}
	fmt.Printf("Account %s now has role %s\n", account.ID, account.AccountType)
}
