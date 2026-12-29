package storage

import (
	"time"
	"uuid"
)

type StoredFile struct {
	FileId    uuid.UUID
	Name      string
	ExpiresAt time.Time
}

type Storage interface {
	New(Name string, ExpiresAt time.Time, File []byte) (uuid.UUID, error)
	GetFromId(FileId uuid.UUID) *StoredFile
	Delete(FileId uuid.UUID)
}
