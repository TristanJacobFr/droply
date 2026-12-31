package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"uuid"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) UpsertIdentity(ctx context.Context, provider, providerID, displayName string) (identity.Account, error) {
	id := uuid.NewV4().String()
	var account identity.Account
	err := r.db.QueryRowContext(ctx, `
  INSERT INTO accounts (id, provider, provider_id, display_name)
  VALUES (?, ?, ?, ?)
  ON CONFLICT(provider, provider_id) DO UPDATE SET display_name = excluded.display_name
  RETURNING id, display_name, account_type
 `, id, provider, providerID, displayName).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	return account, err
}

func (r *AccountRepository) SetAccountType(ctx context.Context, provider, providerID string, role identity.AccountType) (identity.Account, error) {
	var account identity.Account
	err := r.db.QueryRowContext(ctx, `
  UPDATE accounts SET account_type = ? WHERE provider = ? AND provider_id = ?
  RETURNING id, display_name, account_type
 `, role, provider, providerID).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.Account{}, identity.ErrAccountNotFound
	}
	return account, err
}
