package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
	"uuid"
)

// PendingUpload represents content that is staged but not available for download.
// The caller must complete or abort it after validating the remaining input.
type PendingUpload struct {
	id   uuid.UUID
	size int64
}

func (s *Service) StageUpload(ctx context.Context, name string, content io.Reader) (PendingUpload, error) {
	if err := s.policy.validateName(name); err != nil {
		return PendingUpload{}, err
	}
	id := uuid.NewV4()
	reserved, err := s.repository.CreatePending(ctx, id, name, time.Now().Add(s.policy.PendingTTL), s.policy.MaxUploadBytes, s.policy.MaxStorageBytes)
	if err != nil {
		return PendingUpload{}, err
	}
	limitErr := ErrTooLarge
	if reserved < s.policy.MaxUploadBytes {
		limitErr = ErrQuotaExceeded
	}
	reader := &uploadReader{reader: content, remaining: reserved, limitErr: limitErr}
	staged := PendingUpload{id: id}
	if err := s.storage.Save(ctx, id, reader); err != nil {
		return PendingUpload{}, errors.Join(err, s.AbortUpload(ctx, staged))
	}
	staged.size = reserved - reader.remaining
	return staged, nil
}

func (s *Service) CompleteUpload(ctx context.Context, staged PendingUpload, ownerID *string, duration string) (uuid.UUID, error) {
	ttl, err := s.policy.duration(duration)
	if err != nil {
		return uuid.Nil(), err
	}
	now := time.Now().UTC()
	if err := s.repository.CompleteUpload(ctx, staged.id, ownerID, now.Add(ttl), staged.size, now); err != nil {
		return uuid.Nil(), err
	}
	return staged.id, nil
}

func (s *Service) AbortUpload(ctx context.Context, staged PendingUpload) error {
	// Cancellation of the request must not prevent compensation.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	now := time.Now().UTC()
	claimed, err := s.repository.ExpirePending(ctx, staged.id, now)
	if err != nil {
		return fmt.Errorf("mark incomplete upload %s: %w", staged.id, err)
	}
	if !claimed {
		return nil
	} // Already completed or removed.
	if err := s.storage.Delete(ctx, staged.id); err != nil {
		return fmt.Errorf("remove incomplete upload %s: %w", staged.id, err)
	}
	_, err = s.repository.DeleteExpired(ctx, staged.id, now)
	return err
}

// uploadReader permits an exact-limit upload and rejects the first extra byte.
type uploadReader struct {
	reader    io.Reader
	remaining int64
	limitErr  error
}

func (r *uploadReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		var extra [1]byte
		n, err := r.reader.Read(extra[:])
		if n > 0 {
			return 0, r.limitErr
		}
		return 0, err
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	return n, err
}
