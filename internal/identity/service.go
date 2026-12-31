package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

const SessionDuration = 30 * 24 * time.Hour

var (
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
	UpsertIdentity(provider, providerID, displayName string) (Account, error)
	CreateSession(accountID, tokenHash string, expiresAt time.Time) error
	AccountBySession(tokenHash string) (Account, error)
	DeleteSession(tokenHash string) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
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
	account, err := s.repository.UpsertIdentity(provider.Name(), profile.ID, profile.DisplayName)
	if err != nil {
		return Account{}, "", ErrSaveAccount
	}
	token, err := NewToken()
	if err != nil {
		return Account{}, "", ErrCreateSession
	}
	if err := s.repository.CreateSession(account.ID, tokenHash(token), time.Now().Add(SessionDuration)); err != nil {
		return Account{}, "", ErrCreateSession
	}
	return account, token, nil
}

func (s *Service) AccountBySession(token string) (Account, error) {
	return s.repository.AccountBySession(tokenHash(token))
}

func (s *Service) Logout(token string) error {
	return s.repository.DeleteSession(tokenHash(token))
}
