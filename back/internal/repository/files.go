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

func (r *FileRepository) Create(id uuid.UUID, name string, expiresAt time.Time) error {
	_, err := r.db.Exec("INSERT INTO files (fileId, name, expiresAt) VALUES (?, ?, ?)", id, name, expiresAt)
	return err
}

func (r *FileRepository) GetByID(id uuid.UUID) (file.Metadata, error) {
	var metadata file.Metadata
	err := r.db.QueryRow("SELECT fileId, name, expiresAt FROM files WHERE fileId = ?", id).
		Scan(&metadata.ID, &metadata.Name, &metadata.ExpiresAt)
	return metadata, err
}
