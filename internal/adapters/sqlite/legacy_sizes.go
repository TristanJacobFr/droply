package sqlite

import (
	"context"
	"errors"
	"io/fs"
	"uuid"
)

// BackfillLegacySizes records actual sizes of files created before migration 008.
// Missing content retains its conservative reservation until the row is purged.
func (r *FileRepository) BackfillLegacySizes(ctx context.Context, stat func(context.Context, uuid.UUID) (int64, error)) (int, error) {
	after := ""
	missing := 0
	for {
		rows, err := r.db.QueryContext(ctx, "SELECT fileId FROM files WHERE state = 'ready' AND size IS NULL AND fileId > ? ORDER BY fileId LIMIT 100", after)
		if err != nil {
			return missing, err
		}
		var ids []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return missing, err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return missing, err
		}
		if err := rows.Close(); err != nil {
			return missing, err
		}
		for _, id := range ids {
			after = id.String()
			size, err := stat(ctx, id)
			if errors.Is(err, fs.ErrNotExist) {
				missing++
				continue
			}
			if err != nil {
				return missing, err
			}
			if _, err := r.db.ExecContext(ctx, "UPDATE files SET size = ? WHERE fileId = ? AND state = 'ready' AND size IS NULL", size, id); err != nil {
				return missing, err
			}
		}
		if len(ids) < 100 {
			return missing, nil
		}
	}
}
