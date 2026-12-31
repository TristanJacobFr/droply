package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/admin"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

type AdminRepository struct{ db *sql.DB }

func NewAdminRepository(db *sql.DB) *AdminRepository { return &AdminRepository{db: db} }

func (r *AdminRepository) Statistics(ctx context.Context, now time.Time) (admin.Statistics, error) {
	var stats admin.Statistics
	// One statement gives a consistent snapshot of the database.
	err := r.db.QueryRowContext(ctx, `
  SELECT count(*),
   count(*) FILTER (WHERE state = 'ready' AND expiresAt > ?),
   count(*) FILTER (WHERE state = 'ready' AND expiresAt <= ?),
   count(*) FILTER (WHERE state = 'pending'),
   count(*) FILTER (WHERE state = 'deleting'),
   (SELECT bytes FROM storage_usage WHERE id = 1),
   (SELECT count(*) FROM accounts),
   (SELECT count(*) FROM accounts WHERE account_type = ?),
   (SELECT count(*) FROM sessions WHERE expires_at > ?)
  FROM files
 `, timestamp(now), timestamp(now), identity.AccountTypeAdmin, timestamp(now)).Scan(
		&stats.TotalFiles, &stats.ActiveFiles, &stats.ExpiredFiles, &stats.PendingFiles, &stats.DeletingFiles,
		&stats.ReservedBytes, &stats.Accounts, &stats.Admins, &stats.ActiveSessions,
	)
	return stats, err
}
