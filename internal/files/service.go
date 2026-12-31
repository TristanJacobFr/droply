package files

import (
	"database/sql"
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
	Create(id uuid.UUID, name string, authorID *string, expiresAt time.Time) error
	GetByID(id uuid.UUID) (Metadata, error)
	ListByAuthorID(authorID string, now time.Time) ([]Summary, error)
}

type Storage interface {
	Save(id uuid.UUID, content io.Reader) error
	Open(id uuid.UUID) (io.ReadCloser, int64, error)
	Delete(id uuid.UUID) error
}

type Service struct {
	repository Repository
	storage    Storage
}

func NewService(repository Repository, storage Storage) *Service {
	return &Service{repository: repository, storage: storage}
}

func (s *Service) RegisterNewFile(name string, expiresAt time.Time, authorID *string, content io.Reader) (uuid.UUID, error) {
	id := uuid.NewV4()
	if err := s.storage.Save(id, content); err != nil {
		return uuid.Nil(), err
	}
	if err := s.repository.Create(id, name, authorID, expiresAt); err != nil {
		_ = s.storage.Delete(id)
		return uuid.Nil(), err
	}
	return id, nil
}

func (s *Service) GetFileByID(id uuid.UUID) (File, error) {
	metadata, err := s.repository.GetByID(id)
	if err != nil {
		return File{}, err
	}
	if !metadata.ExpiresAt.After(time.Now()) {
		return File{}, sql.ErrNoRows
	}
	content, size, err := s.storage.Open(id)
	if err != nil {
		return File{}, err
	}
	return File{Metadata: metadata, Content: content, Size: size}, nil
}

func (s *Service) ListByAuthorID(authorID string) ([]Summary, error) {
	return s.repository.ListByAuthorID(authorID, time.Now())
}
