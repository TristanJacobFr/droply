package storage

import (
	"io"
	"os"
	"path/filepath"
	"uuid"
)

type LocalStorage struct{}

const filePath = "data/files"

func (LocalStorage) Save(id uuid.UUID, content io.Reader) error {
	if err := os.MkdirAll(filePath, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filePath, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(filePath, id.String()))
}

func (LocalStorage) Open(id uuid.UUID) (io.ReadCloser, int64, error) {
	f, err := os.Open(filepath.Join(filePath, id.String()))
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}

func (LocalStorage) Delete(id uuid.UUID) error {
	return os.Remove(filepath.Join(filePath, id.String()))
}
