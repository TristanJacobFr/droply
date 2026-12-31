package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

type SessionRepository struct{ db *sql.DB }

func NewSessionRepository(db *sql.DB) *SessionRepository { return &SessionRepository{db: db} }

func (r *SessionRepository) CreateSession(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (?, ?, ?)", tokenHash, accountID, timestamp(expiresAt))
	return err
}

func (r *SessionRepository) AccountBySession(ctx context.Context, tokenHash string) (identity.Account, error) {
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

func (r *SessionRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", tokenHash)
	return err
}

func (r *SessionRepository) PurgeExpiredSessions(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", timestamp(cutoff))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
