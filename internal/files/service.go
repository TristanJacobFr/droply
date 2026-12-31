package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
	"uuid"
)

type Metadata struct {
	ID        uuid.UUID
	Name      string
	ExpiresAt time.Time
	Author    string
}

type Summary struct {
	ID        uuid.UUID `json:"fileId"`
	Name      string    `json:"name"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type File struct {
	Metadata
	Content io.ReadCloser
	Size    int64
}

type Repository interface {
	Create(ctx context.Context, id uuid.UUID, name string, authorID *string, expiresAt time.Time) error
	GetByID(ctx context.Context, id uuid.UUID) (Metadata, error)
	ListByAuthorID(ctx context.Context, authorID string, now time.Time) ([]Summary, error)
	ListExpired(ctx context.Context, cutoff time.Time, after string, limit int) ([]uuid.UUID, error)
	DeleteExpired(ctx context.Context, id uuid.UUID, cutoff time.Time) (bool, error)
}

type Storage interface {
	Save(ctx context.Context, id uuid.UUID, content io.Reader) error
	Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repository Repository
	storage    Storage
}

func NewService(repository Repository, storage Storage) *Service {
	return &Service{repository: repository, storage: storage}
}

func (s *Service) RegisterNewFile(ctx context.Context, name string, expiresAt time.Time, authorID *string, content io.Reader) (uuid.UUID, error) {
	id := uuid.NewV4()
	if err := s.storage.Save(ctx, id, content); err != nil {
		return uuid.Nil(), err
	}
	if err := s.repository.Create(ctx, id, name, authorID, expiresAt); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if cleanupErr := s.storage.Delete(cleanupCtx, id); cleanupErr != nil {
			return uuid.Nil(), errors.Join(err, fmt.Errorf("clean up file %s: %w", id, cleanupErr))
		}
		return uuid.Nil(), err
	}
	return id, nil
}

func (s *Service) GetFileByID(ctx context.Context, id uuid.UUID) (File, error) {
	metadata, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return File{}, err
	}
	if !metadata.ExpiresAt.After(time.Now()) {
		return File{}, ErrExpired
	}
	content, size, err := s.storage.Open(ctx, id)
	if err != nil {
		return File{}, err
	}
	return File{Metadata: metadata, Content: content, Size: size}, nil
}

func (s *Service) ListByAuthorID(ctx context.Context, authorID string) ([]Summary, error) {
	return s.repository.ListByAuthorID(ctx, authorID, time.Now())
}
