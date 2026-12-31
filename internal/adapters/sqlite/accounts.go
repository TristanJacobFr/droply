package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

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
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (id, provider, provider_id, display_name)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(provider, provider_id) DO UPDATE SET display_name = excluded.display_name
	`, id, provider, providerID, displayName)
	if err != nil {
		return identity.Account{}, err
	}
	var account identity.Account
	err = r.db.QueryRowContext(ctx, "SELECT id, display_name, account_type FROM accounts WHERE provider = ? AND provider_id = ?", provider, providerID).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	return account, err
}

func (r *AccountRepository) CreateSession(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (?, ?, ?)", tokenHash, accountID, timestamp(expiresAt))
	return err
}

func (r *AccountRepository) AccountBySession(ctx context.Context, tokenHash string) (identity.Account, error) {
	var account identity.Account
	err := r.db.QueryRowContext(ctx, `
		SELECT accounts.id, accounts.display_name, accounts.account_type
		FROM sessions JOIN accounts ON accounts.id = sessions.account_id
		WHERE sessions.token_hash = ? AND sessions.expires_at > ?
	`, tokenHash, timestamp(time.Now())).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.Account{}, identity.ErrInvalidSession
	}
	return account, err
}

func (r *AccountRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", tokenHash)
	return err
}

func (r *AccountRepository) PurgeExpiredSessions(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", timestamp(cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
