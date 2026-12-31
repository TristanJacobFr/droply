package identity

import (
	"context"
	"time"
)

func (s *Service) AccountBySession(ctx context.Context, token string) (Account, error) {
	if token == "" {
		return Account{}, ErrInvalidSession
	}
	return s.sessions.AccountBySession(ctx, tokenHash(token))
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.sessions.DeleteSession(ctx, tokenHash(token))
}

func (s *Service) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	return s.sessions.PurgeExpiredSessions(ctx, time.Now().UTC())
}
