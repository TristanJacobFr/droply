package files

import (
	"io"
	"time"
	"uuid"
)

type Metadata struct {
	ID        uuid.UUID
	Name      string
	ExpiresAt time.Time
	Author    string
	OwnerID   *string
	// Size is absent for files uploaded before size became persisted.
	Size *int64
}

func (m Metadata) IsExpired(now time.Time) bool {
	return !m.ExpiresAt.After(now)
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

type Info struct {
	Metadata
	Size int64
}
