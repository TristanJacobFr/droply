package local

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"uuid"
)

type LocalStorage struct{}

const filePath = "data/files"

func (LocalStorage) Save(ctx context.Context, id uuid.UUID, content io.Reader) error {
	if err := os.MkdirAll(filePath, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filePath, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, contextReader{ctx: ctx, reader: content}); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(filePath, id.String()))
}

func (LocalStorage) Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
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

func (LocalStorage) Delete(ctx context.Context, id uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Remove(filepath.Join(filePath, id.String()))
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
