package repository

import (
	"database/sql"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/file"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(id uuid.UUID, name string, authorID *string, expiresAt time.Time) error {
	_, err := r.db.Exec("INSERT INTO files (fileId, name, author_id, expiresAt) VALUES (?, ?, ?, ?)", id, name, authorID, expiresAt)
	return err
}

func (r *FileRepository) GetByID(id uuid.UUID) (file.Metadata, error) {
	var metadata file.Metadata
	err := r.db.QueryRow(`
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
	return metadata, err
}

func (r *FileRepository) ListByAuthorID(authorID string, now time.Time) ([]file.Summary, error) {
	rows, err := r.db.Query(`
		SELECT fileId, name, expiresAt
		FROM files
		WHERE author_id = ? AND expiresAt > ?
		ORDER BY expiresAt DESC, fileId DESC
	`, authorID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]file.Summary, 0)
	for rows.Next() {
		var entry file.Summary
		if err := rows.Scan(&entry.ID, &entry.Name, &entry.ExpiresAt); err != nil {
			return nil, err
		}
		files = append(files, entry)
	}
	return files, rows.Err()
}
