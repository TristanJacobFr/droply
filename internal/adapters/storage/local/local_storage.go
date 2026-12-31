package local

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"uuid"
)

type LocalStorage struct{ root string }

func New(root string) *LocalStorage { return &LocalStorage{root: root} }

func (s LocalStorage) Save(ctx context.Context, id uuid.UUID, content io.Reader) error {
	if err := os.MkdirAll(s.root, 0755); err != nil {
		return err
	}
	tmp, err := os.OpenFile(filepath.Join(s.root, ".upload-"+id.String()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
	return os.Rename(tmp.Name(), filepath.Join(s.root, id.String()))
}

func (s LocalStorage) Open(ctx context.Context, id uuid.UUID) (io.ReadCloser, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	f, err := os.Open(filepath.Join(s.root, id.String()))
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

func (s LocalStorage) Delete(ctx context.Context, id uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, name := range []string{id.String(), ".upload-" + id.String()} {
		if err := os.Remove(filepath.Join(s.root, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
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

func (s LocalStorage) Stat(ctx context.Context, id uuid.UUID) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	info, err := os.Stat(filepath.Join(s.root, id.String()))
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
