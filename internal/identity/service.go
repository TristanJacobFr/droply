package identity

import "time"

type Service struct {
	accounts        AccountRepository
	sessions        SessionRepository
	sessionDuration time.Duration
}

func NewService(accounts AccountRepository, sessions SessionRepository, sessionDuration time.Duration) *Service {
	return &Service{accounts: accounts, sessions: sessions, sessionDuration: sessionDuration}
}
