package sqlite

import (
	"context"
	"database/sql"
	"time"
)

type UsageStats struct {
	ReservedBytes int64
	ExpiredFiles  int64
}

func StorageStats(ctx context.Context, db *sql.DB) (UsageStats, error) {
	var stats UsageStats
	err := db.QueryRowContext(ctx, `
  SELECT bytes, (SELECT count(*) FROM files WHERE expiresAt <= ?)
  FROM storage_usage WHERE id = 1
 `, timestamp(time.Now())).Scan(&stats.ReservedBytes, &stats.ExpiredFiles)
	return stats, err
}
