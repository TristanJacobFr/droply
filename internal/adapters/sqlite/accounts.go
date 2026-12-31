package sqlite

import (
	"database/sql"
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

func (r *AccountRepository) UpsertIdentity(provider, providerID, displayName string) (identity.Account, error) {
	id := uuid.NewV4().String()
	_, err := r.db.Exec(`
		INSERT INTO accounts (id, provider, provider_id, display_name)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(provider, provider_id) DO UPDATE SET display_name = excluded.display_name
	`, id, provider, providerID, displayName)
	if err != nil {
		return identity.Account{}, err
	}
	var account identity.Account
	err = r.db.QueryRow("SELECT id, display_name, account_type FROM accounts WHERE provider = ? AND provider_id = ?", provider, providerID).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	return account, err
}

func (r *AccountRepository) CreateSession(accountID, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.Exec("INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (?, ?, ?)", tokenHash, accountID, expiresAt.UTC())
	return err
}

func (r *AccountRepository) AccountBySession(tokenHash string) (identity.Account, error) {
	var account identity.Account
	err := r.db.QueryRow(`
		SELECT accounts.id, accounts.display_name, accounts.account_type
		FROM sessions JOIN accounts ON accounts.id = sessions.account_id
		WHERE sessions.token_hash = ? AND sessions.expires_at > ?
	`, tokenHash, time.Now().UTC()).Scan(&account.ID, &account.DisplayName, &account.AccountType)
	return account, err
}

func (r *AccountRepository) DeleteSession(tokenHash string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE token_hash = ?", tokenHash)
	return err
}
