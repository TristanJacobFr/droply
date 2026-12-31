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

func (r *FileRepository) CreatePending(ctx context.Context, id uuid.UUID, name string, deadline time.Time) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO files (fileId, name, expiresAt, state) VALUES (?, ?, ?, 'pending')", id, name, timestamp(deadline))
	return err
}

func (r *FileRepository) CompleteUpload(ctx context.Context, id uuid.UUID, authorID *string, expiresAt time.Time, size int64, now time.Time) error {
	result, err := r.db.ExecContext(ctx, "UPDATE files SET author_id = ?, expiresAt = ?, size = ?, state = 'ready' WHERE fileId = ? AND state = 'pending' AND expiresAt > ?", authorID, timestamp(expiresAt), size, id, timestamp(now))
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return files.ErrUploadExpired
	}
	return nil
}

func (r *FileRepository) ExpirePending(ctx context.Context, id uuid.UUID, now time.Time) (bool, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE files SET state = 'deleting', expiresAt = ? WHERE fileId = ? AND state = 'pending'", timestamp(now), id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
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
			files.expiresAt, files.size
		FROM files
		LEFT JOIN accounts ON accounts.id = files.author_id
		WHERE files.fileId = ? AND files.state = 'ready'
	`, id).Scan(&metadata.ID, &metadata.Name, &metadata.Author, &metadata.ExpiresAt, &metadata.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return files.Metadata{}, files.ErrNotFound
	}
	return metadata, err
}

func (r *FileRepository) ListByAuthorID(ctx context.Context, authorID string, now time.Time, request files.PageRequest) ([]files.Summary, error) {
	query := "SELECT fileId, name, expiresAt FROM files WHERE author_id = ? AND state = 'ready' AND expiresAt > ?"
	args := []any{authorID, timestamp(now)}
	if request.Before != nil {
		query += " AND (expiresAt, fileId) < (?, ?)"
		args = append(args, timestamp(request.Before.ExpiresAt), request.Before.ID)
	}
	query += " ORDER BY expiresAt DESC, fileId DESC LIMIT ?"
	args = append(args, request.Limit)
	rows, err := r.db.QueryContext(ctx, query, args...)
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

func (r *FileRepository) ListExpired(ctx context.Context, cutoff time.Time, after string, limit int) ([]uuid.UUID, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT fileId FROM files WHERE expiresAt <= ? AND fileId > ? ORDER BY fileId LIMIT ?", timestamp(cutoff), after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *FileRepository) DeleteExpired(ctx context.Context, id uuid.UUID, cutoff time.Time) (bool, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM files WHERE fileId = ? AND expiresAt <= ?", id, timestamp(cutoff))
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
