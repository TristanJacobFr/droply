package identity

import (
	"context"
	"fmt"
	"time"
)

func (s *Service) SignIn(ctx context.Context, provider Provider, code string) (Account, string, error) {
	profile, err := provider.Profile(ctx, code)
	if err != nil {
		return Account{}, "", err
	}
	if profile.ID == "" || provider.Name() == "" {
		return Account{}, "", ErrInvalidProfile
	}
	account, err := s.accounts.UpsertIdentity(ctx, provider.Name(), profile.ID, profile.DisplayName)
	if err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrSaveAccount, err)
	}
	token, err := NewToken()
	if err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrCreateSession, err)
	}
	if err := s.sessions.CreateSession(ctx, account.ID, tokenHash(token), time.Now().Add(s.sessionDuration)); err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrCreateSession, err)
	}
	return account, token, nil
}
