package storage

import (
	"os"
	"time"
	"uuid"
)

type LocalStorage struct{}

const file_path string = "data/files/"

func (c LocalStorage) New(Name string, ExpiresAt time.Time, File []byte) (uuid.UUID, error) {

	fileId := uuid.NewV4()
	if err := os.MkdirAll(file_path, 0755); err != nil {
		return fileId, err
	}
	if err := os.WriteFile(file_path+fileId.String(), File, 0644); err != nil {
		return fileId, err
	}

	return fileId, nil
}
