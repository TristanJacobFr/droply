package files

import (
	"context"
	"fmt"
	"time"
	"uuid"
)

// DeleteOwned revokes access to a file only if it belongs to the caller.
func (s *Service) DeleteOwned(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	if ownerID == "" {
		return false, ErrNotFound
	}
	return s.delete(ctx, id, &ownerID)
}

// DeleteAny is reserved for trusted administrative callers.
func (s *Service) DeleteAny(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.delete(ctx, id, nil)
}

func (s *Service) delete(ctx context.Context, id uuid.UUID, ownerID *string) (bool, error) {
	now := time.Now().UTC()
	immediate, err := s.repository.ClaimDeletion(ctx, id, ownerID, now)
	if err != nil || !immediate {
		return false, err
	}
	// Access is revoked already. Finish cleanup even if the request disconnects.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err = s.removeExpired(ctx, id, now)
	return err == nil, err
}

func (s *Service) removeExpired(ctx context.Context, id uuid.UUID, cutoff time.Time) (bool, error) {
	if err := s.storage.Delete(ctx, id); err != nil {
		return false, fmt.Errorf("delete content %s: %w", id, err)
	}
	removed, err := s.repository.DeleteExpired(ctx, id, cutoff)
	if err != nil {
		return false, fmt.Errorf("delete metadata %s: %w", id, err)
	}
	return removed, nil
}
