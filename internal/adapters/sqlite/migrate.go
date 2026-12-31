package sqlite

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"time"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	for _, file := range files {
		if err := applyMigration(db, file); err != nil {
			return fmt.Errorf("migration %s: %w", file, err)
		}
	}

	return nil
}

func applyMigration(db *sql.DB, file string) error {
	// The immediate transaction acquires the write lock before checking the ledger.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var applied bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = ?)", file).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return nil
	}
	migration, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(string(migration)); err != nil {
		return err
	}
	if file == "migrations/007_expiration_indexes.sql" {
		if err := normalizeExpirations(tx); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("INSERT INTO schema_migrations (filename) VALUES (?)", file); err != nil {
		return err
	}
	return tx.Commit()
}

// Legacy timestamps may contain local time offsets or the Go time.String format.
func normalizeExpirations(tx *sql.Tx) error {
	for _, table := range []struct{ selectSQL, updateSQL string }{
		{"SELECT fileId, expiresAt FROM files", "UPDATE files SET expiresAt = ? WHERE fileId = ?"},
		{"SELECT token_hash, expires_at FROM sessions", "UPDATE sessions SET expires_at = ? WHERE token_hash = ?"},
	} {
		rows, err := tx.Query(table.selectSQL)
		if err != nil {
			return err
		}
		type expiration struct {
			id string
			at time.Time
		}
		var entries []expiration
		for rows.Next() {
			var entry expiration
			if err := rows.Scan(&entry.id, &entry.at); err != nil {
				rows.Close()
				return err
			}
			entries = append(entries, entry)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, entry := range entries {
			if _, err := tx.Exec(table.updateSQL, timestamp(entry.at), entry.id); err != nil {
				return err
			}
		}
	}
	return nil
}
