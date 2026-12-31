package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/storage/local"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	localstorage := local.New(cfg.StoragePath())
	db, err := sqlite.Open(cfg.DatabasePath())
	if err != nil {
		log.Fatalf("Unable to open db: %v", err)
	}
	defer db.Close()

	count, err := purge(db, localstorage)
	fmt.Printf("%d fichier(s) supprimé(s)\n", count)
	if err != nil {
		log.Fatal(err)
	}
}

func purge(db *sql.DB, localstorage *local.LocalStorage) (int, error) {
	rows, err := db.Query("SELECT fileId FROM files WHERE expiresAt <= ?", time.Now().UTC().Format("2006-01-02 15:04:05.000000000"))
	if err != nil {
		return 0, fmt.Errorf("list expired files: %w", err)
	}

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, fmt.Errorf("read expired file ID: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("list expired files: %w", err)
	}
	if err := rows.Close(); err != nil {
		return 0, fmt.Errorf("close expired file list: %w", err)
	}

	count := 0
	for _, id := range ids {
		err := localstorage.Delete(context.Background(), id)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return count, fmt.Errorf("delete file %s: %w", id, err)
		}
		if _, err := db.Exec("DELETE FROM files WHERE fileId = ?", id); err != nil {
			return count, fmt.Errorf("delete file record %s: %w", id, err)
		}
		if err == nil {
			count++
		}
	}
	return count, nil
}
