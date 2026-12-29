package repository

import (
	"database/sql"
	"log"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/storage"
)

type FileRepository struct {
	db      *sql.DB
	storage *storage.LocalStorage
}

func (fr FileRepository) RegisterNewFile(Name string, ExpiresAt time.Time, File []byte) uuid.UUID {
	fileId, err := fr.storage.New(Name, ExpiresAt, File)
	if err != nil {
		log.Fatal(err)
	}

	fr.db.Exec("INSERT INTO `files` ('fileId', 'Name', 'ExpiresAt') VALUES (?, ?, ?)",
		fileId, Name, ExpiresAt)

	return fileId
}

func NewFileRepository(db *sql.DB, s *storage.LocalStorage) *FileRepository {
	return &FileRepository{db: db, storage: s}
}
