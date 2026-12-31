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

// Reserve capacity before writing. The immediate transaction serializes admissions,
// including across multiple processes sharing the database.
func (r *FileRepository) CreatePending(ctx context.Context, id uuid.UUID, name string, deadline time.Time, maxBytes, storageLimit int64) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	reserve := maxBytes
	if storageLimit > 0 {
		var used int64
		// Older unknown sizes are conservatively charged the previous 2 GiB limit.
		if err := tx.QueryRowContext(ctx, "SELECT bytes FROM storage_usage WHERE id = 1").Scan(&used); err != nil {
			return 0, err
		}
		reserve = min(maxBytes, storageLimit-used)
		if reserve <= 0 {
			return 0, files.ErrQuotaExceeded
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO files (fileId, name, expiresAt, state, size) VALUES (?, ?, ?, 'pending', ?)", id, name, timestamp(deadline), reserve); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return reserve, nil
}

func (r *FileRepository) CompleteUpload(ctx context.Context, id uuid.UUID, authorID *string, expiresAt time.Time, size int64, now time.Time) error {
	result, err := r.db.ExecContext(ctx, "UPDATE files SET author_id = ?, expiresAt = ?, size = ?, state = 'ready' WHERE fileId = ? AND state = 'pending' AND expiresAt > ? AND size >= ?", authorID, timestamp(expiresAt), size, id, timestamp(now), size)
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
	result, err := r.db.ExecContext(ctx, "UPDATE files SET state = 'deleting', expiresAt = min(expiresAt, ?) WHERE fileId = ? AND state IN ('pending', 'deleting')", timestamp(now), id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	if err != nil || count > 0 {
		return count > 0, err
	}
	// A purge may have already removed the row while a stalled writer was
	// recovering. Its UUID cannot be reused, so its physical content is safe
	// to remove. A committed ready file must never be removed by compensation.
	var state string
	err = r.db.QueryRowContext(ctx, "SELECT state FROM files WHERE fileId = ?", id).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return state == "deleting", nil
}

// A pending upload has an active writer. Revoke its publication immediately
// but leave the original deadline so cleanup cannot race a stalled writer.
func (r *FileRepository) ClaimDeletion(ctx context.Context, id uuid.UUID, ownerID *string, now time.Time) (bool, error) {
	var immediate bool
	err := r.db.QueryRowContext(ctx, `
  UPDATE files SET state = 'deleting',
   expiresAt = CASE WHEN state = 'ready' THEN min(expiresAt, ?) ELSE expiresAt END
  WHERE fileId = ? AND (? IS NULL OR author_id = ?)
  RETURNING expiresAt <= ?
 `, timestamp(now), id, ownerID, ownerID, timestamp(now)).Scan(&immediate)
	if errors.Is(err, sql.ErrNoRows) {
		return false, files.ErrNotFound
	}
	return immediate, err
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
			files.expiresAt, files.size, files.author_id
		FROM files
		LEFT JOIN accounts ON accounts.id = files.author_id
		WHERE files.fileId = ? AND files.state = 'ready'
	`, id).Scan(&metadata.ID, &metadata.Name, &metadata.Author, &metadata.ExpiresAt, &metadata.Size, &metadata.OwnerID)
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

func (r *FileRepository) ListAll(ctx context.Context, request files.PageRequest) ([]files.AdminFile, error) {
	query := `
  SELECT files.fileId, files.name, files.expiresAt,
   CASE WHEN files.author_id IS NULL THEN 'Anonyme'
        WHEN accounts.id IS NULL THEN 'Compte supprimé'
        ELSE accounts.display_name END,
   files.author_id, files.size, files.state
  FROM files LEFT JOIN accounts ON accounts.id = files.author_id
 `
	var args []any
	if request.Before != nil {
		query += " WHERE (files.expiresAt, files.fileId) < (?, ?)"
		args = append(args, timestamp(request.Before.ExpiresAt), request.Before.ID)
	}
	query += " ORDER BY files.expiresAt DESC, files.fileId DESC LIMIT ?"
	args = append(args, request.Limit)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]files.AdminFile, 0)
	for rows.Next() {
		var entry files.AdminFile
		if err := rows.Scan(&entry.ID, &entry.Name, &entry.ExpiresAt, &entry.Author, &entry.OwnerID, &entry.Size, &entry.State); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
