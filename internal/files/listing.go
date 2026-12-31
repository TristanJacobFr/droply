package files

import (
	"context"
	"time"
	"uuid"
)

const DefaultPageSize = 100
const MaxPageSize = 200

type Cursor struct {
	ExpiresAt time.Time
	ID        uuid.UUID
}

type PageRequest struct {
	Limit  int
	Before *Cursor
}

type Page struct {
	Files []Summary
	Next  *Cursor
}

func (s *Service) ListByAuthorID(ctx context.Context, authorID string, request PageRequest) (Page, error) {
	if request.Limit == 0 {
		request.Limit = DefaultPageSize
	}
	if request.Limit < 1 || request.Limit > MaxPageSize {
		return Page{}, ErrInvalidPageSize
	}
	request.Limit++
	entries, err := s.repository.ListByAuthorID(ctx, authorID, time.Now().UTC(), request)
	if err != nil {
		return Page{}, err
	}
	page := Page{Files: entries}
	if page.Files == nil {
		page.Files = []Summary{}
	}
	if len(entries) == request.Limit {
		page.Files = entries[:request.Limit-1]
		last := page.Files[len(page.Files)-1]
		page.Next = &Cursor{ExpiresAt: last.ExpiresAt, ID: last.ID}
	}
	return page, nil
}
