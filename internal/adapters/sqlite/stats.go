package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
)

func StorageStats(ctx context.Context, db *sql.DB) (metrics.StorageStats, error) {
	var stats metrics.StorageStats
	err := db.QueryRowContext(ctx, `
  SELECT bytes, (SELECT count(*) FROM files WHERE expiresAt <= ?)
  FROM storage_usage WHERE id = 1
 `, timestamp(time.Now())).Scan(&stats.ReservedBytes, &stats.ExpiredFiles)
	return stats, err
}
