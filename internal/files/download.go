package files

import (
	"context"
	"time"
	"uuid"
)

func (s *Service) metadata(ctx context.Context, id uuid.UUID) (Metadata, error) {
	metadata, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return Metadata{}, err
	}
	if metadata.IsExpired(time.Now()) {
		return Metadata{}, ErrExpired
	}
	return metadata, nil
}

func (s *Service) GetFileByID(ctx context.Context, id uuid.UUID) (File, error) {
	metadata, err := s.metadata(ctx, id)
	if err != nil {
		return File{}, err
	}
	content, size, err := s.storage.Open(ctx, id)
	if err != nil {
		return File{}, err
	}
	return File{Metadata: metadata, Content: content, Size: size}, nil
}

func (s *Service) FileInfo(ctx context.Context, id uuid.UUID) (Info, error) {
	metadata, err := s.metadata(ctx, id)
	if err != nil {
		return Info{}, err
	}
	if metadata.Size != nil {
		return Info{Metadata: metadata, Size: *metadata.Size}, nil
	}
	// Legacy rows are served without opening the content stream.
	size, err := s.storage.Stat(ctx, id)
	if err != nil {
		return Info{}, err
	}
	return Info{Metadata: metadata, Size: size}, nil
}
