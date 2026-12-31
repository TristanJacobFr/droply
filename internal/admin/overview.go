package admin

import (
	"context"
	"time"
)

// Statistics is a read projection across accounts, sessions and file storage.
type Statistics struct {
	TotalFiles     int64 `json:"totalFiles"`
	ActiveFiles    int64 `json:"activeFiles"`
	ExpiredFiles   int64 `json:"expiredFiles"`
	PendingFiles   int64 `json:"pendingFiles"`
	DeletingFiles  int64 `json:"deletingFiles"`
	ReservedBytes  int64 `json:"reservedBytes"`
	Accounts       int64 `json:"accounts"`
	Admins         int64 `json:"admins"`
	ActiveSessions int64 `json:"activeSessions"`
}

type Repository interface {
	Statistics(ctx context.Context, now time.Time) (Statistics, error)
}

type Overview struct {
	Statistics
	MaxStorageBytes int64 `json:"maxStorageBytes"`
	MaxUploadBytes  int64 `json:"maxUploadBytes"`
	UptimeSeconds   int64 `json:"uptimeSeconds"`
}

type Service struct {
	repository      Repository
	maxStorageBytes int64
	maxUploadBytes  int64
	startedAt       time.Time
}

func NewService(repository Repository, maxStorageBytes, maxUploadBytes int64) *Service {
	return &Service{repository: repository, maxStorageBytes: maxStorageBytes, maxUploadBytes: maxUploadBytes, startedAt: time.Now()}
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	stats, err := s.repository.Statistics(ctx, time.Now().UTC())
	if err != nil {
		return Overview{}, err
	}
	return Overview{Statistics: stats, MaxStorageBytes: s.maxStorageBytes, MaxUploadBytes: s.maxUploadBytes, UptimeSeconds: int64(time.Since(s.startedAt) / time.Second)}, nil
}
