package identity

import (
	"context"
	"time"
)

type AccountRepository interface {
	UpsertIdentity(ctx context.Context, provider, providerID, displayName string) (Account, error)
}

type RoleRepository interface {
	SetAccountType(ctx context.Context, provider, providerID string, role AccountType) (Account, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) error
	AccountBySession(ctx context.Context, tokenHash string) (Account, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	PurgeExpiredSessions(ctx context.Context, cutoff time.Time) (int64, error)
}
