package files

import (
	"context"
	"time"
	"uuid"
)

// AdminFile includes lifecycle state and ownership for the administrative list.
type AdminFile struct {
	ID        uuid.UUID `json:"fileId"`
	Name      string    `json:"name"`
	ExpiresAt time.Time `json:"expiresAt"`
	Author    string    `json:"author"`
	OwnerID   *string   `json:"ownerId"`
	Size      *int64    `json:"size"`
	State     string    `json:"state"`
	Available bool      `json:"available"`
}

type AdminPage struct {
	Files []AdminFile
	Next  *Cursor
}

func (s *Service) ListAll(ctx context.Context, request PageRequest) (AdminPage, error) {
	request, err := validatePageRequest(request)
	if err != nil {
		return AdminPage{}, err
	}
	entries, err := s.repository.ListAll(ctx, request)
	if err != nil {
		return AdminPage{}, err
	}
	page := AdminPage{Files: entries}
	if page.Files == nil {
		page.Files = []AdminFile{}
	}
	if len(entries) == request.Limit {
		page.Files = entries[:request.Limit-1]
		last := page.Files[len(page.Files)-1]
		page.Next = &Cursor{ExpiresAt: last.ExpiresAt, ID: last.ID}
	}
	now := time.Now()
	for i := range page.Files {
		file := &page.Files[i]
		file.Available = file.State == "ready" && file.ExpiresAt.After(now)
		if file.State == "ready" && !file.Available {
			file.State = "expired"
		}
	}
	return page, nil
}
