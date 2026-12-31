package app

import (
	"context"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func SetDiscordRole(ctx context.Context, cfg config.Config, discordID string, role identity.AccountType) (identity.Account, error) {
	deps, err := open(ctx, cfg)
	if err != nil {
		return identity.Account{}, err
	}
	defer deps.db.Close()
	return identity.SetRole(ctx, sqlite.NewAccountRepository(deps.db), "discord", discordID, role)
}
