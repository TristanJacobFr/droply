package files

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const purgeBatchSize = 100

// PurgeExpired removes content before metadata. Storage deletion must be
// idempotent so retries can finish interrupted removals.
func (s *Service) PurgeExpired(ctx context.Context) (int, error) {
	cutoff := time.Now().UTC()
	var after string
	var count int
	var failures error

	for {
		ids, err := s.repository.ListExpired(ctx, cutoff, after, purgeBatchSize)
		if err != nil {
			return count, errors.Join(failures, err)
		}
		for _, id := range ids {
			after = id.String()
			if err := s.storage.Delete(ctx, id); err != nil {
				failures = errors.Join(failures, fmt.Errorf("delete content %s: %w", id, err))
				continue
			}
			removed, err := s.repository.DeleteExpired(ctx, id, cutoff)
			if err != nil {
				failures = errors.Join(failures, fmt.Errorf("delete metadata %s: %w", id, err))
				continue
			}
			if removed {
				count++
			}
		}
		if len(ids) < purgeBatchSize {
			return count, failures
		}
	}
}
