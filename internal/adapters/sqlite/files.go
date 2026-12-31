package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(ctx context.Context, id uuid.UUID, name string, authorID *string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO files (fileId, name, author_id, expiresAt) VALUES (?, ?, ?, ?)", id, name, authorID, timestamp(expiresAt))
	return err
}

func (r *FileRepository) GetByID(ctx context.Context, id uuid.UUID) (files.Metadata, error) {
	var metadata files.Metadata
	err := r.db.QueryRowContext(ctx, `
		SELECT files.fileId, files.name,
			CASE
				WHEN files.author_id IS NULL THEN 'Anonyme'
				WHEN accounts.id IS NULL THEN 'Compte supprimé'
				ELSE accounts.display_name
			END,
			files.expiresAt
		FROM files
		LEFT JOIN accounts ON accounts.id = files.author_id
		WHERE files.fileId = ?
	`, id).Scan(&metadata.ID, &metadata.Name, &metadata.Author, &metadata.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return files.Metadata{}, files.ErrNotFound
	}
	return metadata, err
}

func (r *FileRepository) ListByAuthorID(ctx context.Context, authorID string, now time.Time) ([]files.Summary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT fileId, name, expiresAt
		FROM files
		WHERE author_id = ? AND expiresAt > ?
		ORDER BY expiresAt DESC, fileId DESC
	`, authorID, timestamp(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]files.Summary, 0)
	for rows.Next() {
		var entry files.Summary
		if err := rows.Scan(&entry.ID, &entry.Name, &entry.ExpiresAt); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
