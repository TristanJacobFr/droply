package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const SessionDuration = 30 * 24 * time.Hour

var (
	ErrInvalidSession = errors.New("invalid or expired session")
	ErrExchange       = errors.New("exchange OAuth code")
	ErrFetchProfile   = errors.New("fetch provider profile")
	ErrInvalidProfile = errors.New("invalid provider profile")
	ErrSaveAccount    = errors.New("save account")
	ErrCreateSession  = errors.New("create session")
)

type AccountType string

const AccountTypeUser AccountType = "user"

type Account struct {
	ID          string      `json:"id"`
	DisplayName string      `json:"displayName"`
	AccountType AccountType `json:"accountType"`
}

type Profile struct {
	ID          string
	DisplayName string
}

type Provider interface {
	Name() string
	AuthCodeURL(state string) string
	Profile(ctx context.Context, code string) (Profile, error)
}

type Repository interface {
	UpsertIdentity(ctx context.Context, provider, providerID, displayName string) (Account, error)
	CreateSession(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) error
	AccountBySession(ctx context.Context, tokenHash string) (Account, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	PurgeExpiredSessions(ctx context.Context, cutoff time.Time) (int64, error)
}

type Service struct {
	repository      Repository
	sessionDuration time.Duration
}

func NewService(repository Repository, sessionDuration time.Duration) *Service {
	return &Service{repository: repository, sessionDuration: sessionDuration}
}

func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) SignIn(ctx context.Context, provider Provider, code string) (Account, string, error) {
	profile, err := provider.Profile(ctx, code)
	if err != nil {
		return Account{}, "", err
	}
	account, err := s.repository.UpsertIdentity(ctx, provider.Name(), profile.ID, profile.DisplayName)
	if err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrSaveAccount, err)
	}
	token, err := NewToken()
	if err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrCreateSession, err)
	}
	if err := s.repository.CreateSession(ctx, account.ID, tokenHash(token), time.Now().Add(s.sessionDuration)); err != nil {
		return Account{}, "", fmt.Errorf("%w: %w", ErrCreateSession, err)
	}
	return account, token, nil
}

func (s *Service) AccountBySession(ctx context.Context, token string) (Account, error) {
	return s.repository.AccountBySession(ctx, tokenHash(token))
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repository.DeleteSession(ctx, tokenHash(token))
}

func (s *Service) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	return s.repository.PurgeExpiredSessions(ctx, time.Now().UTC())
}
