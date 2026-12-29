package storage

import (
	"os"
	"path/filepath"
	"uuid"
)

type LocalStorage struct{}

const filePath = "data/files"

func (LocalStorage) Save(id uuid.UUID, content []byte) error {
	if err := os.MkdirAll(filePath, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(filePath, id.String()), content, 0644)
}

func (LocalStorage) Read(id uuid.UUID) ([]byte, error) {
	return os.ReadFile(filepath.Join(filePath, id.String()))
}

func (LocalStorage) Delete(id uuid.UUID) error {
	return os.Remove(filepath.Join(filePath, id.String()))
}
