package app

import (
	"context"
	"errors"
	"testing"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func TestSetDiscordRole(t *testing.T) {
	ctx := context.Background()
	cfg := config.Defaults()
	cfg.DataDir = t.TempDir()
	deps, err := open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NewAccountRepository(deps.db)
	account, err := repo.UpsertIdentity(ctx, "discord", "123", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if account.IsAdmin() {
		t.Fatal("new account is admin")
	}
	deps.db.Close()
	promoted, err := SetDiscordRole(ctx, cfg, "123", identity.AccountTypeAdmin)
	if err != nil || !promoted.IsAdmin() || promoted.ID != account.ID {
		t.Fatalf("promotion: %+v %v", promoted, err)
	}
	if _, err := SetDiscordRole(ctx, cfg, "999", identity.AccountTypeAdmin); !errors.Is(err, identity.ErrAccountNotFound) {
		t.Fatalf("unknown account: %v", err)
	}
	if _, err := SetDiscordRole(ctx, cfg, "123", "superadmin"); !errors.Is(err, identity.ErrInvalidAccountType) {
		t.Fatalf("invalid role: %v", err)
	}
	demoted, err := SetDiscordRole(ctx, cfg, "123", identity.AccountTypeUser)
	if err != nil || demoted.IsAdmin() {
		t.Fatalf("demotion: %+v %v", demoted, err)
	}
}
