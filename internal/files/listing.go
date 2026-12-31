package files

import (
	"context"
	"time"
)

func (s *Service) ListByAuthorID(ctx context.Context, authorID string) ([]Summary, error) {
	return s.repository.ListByAuthorID(ctx, authorID, time.Now().UTC())
}
