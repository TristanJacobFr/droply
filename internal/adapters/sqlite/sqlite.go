package sqlite

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Open configures every connection, including those opened after startup.
func Open(file string) (*sql.DB, error) {
	query := url.Values{
		"_foreign_keys": {"on"},
		"_busy_timeout": {"5000"},
		"_txlock":       {"immediate"},
	}
	var dsn string
	if file == ":memory:" {
		dsn = "file::memory:?" + query.Encode()
	} else {
		path, err := filepath.Abs(file)
		if err != nil {
			return nil, err
		}
		query.Set("_journal_mode", "wal")
		dsn = (&url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}).String()
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite serializes writes; a single connection also preserves :memory: databases.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Fixed-width UTC text preserves chronological ordering in SQLite indexes.
func timestamp(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05.000000000")
}
