package metrics

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

// Counters are process-local. Persistent storage usage is supplied separately.
type Counters struct {
	requests             atomic.Uint64
	serverErrors         atomic.Uint64
	requestDurationNanos atomic.Uint64
	responseBytes        atomic.Uint64
	uploads              atomic.Uint64
	uploadSuccess        atomic.Uint64
	activeUploads        atomic.Int64
}

func (c *Counters) BeginUpload() {
	c.uploads.Add(1)
	c.activeUploads.Add(1)
}

func (c *Counters) Observe(status, size int, duration time.Duration, upload bool) {
	c.requests.Add(1)
	if status >= 500 {
		c.serverErrors.Add(1)
	}
	if size > 0 {
		c.responseBytes.Add(uint64(size))
	}
	c.requestDurationNanos.Add(uint64(duration))
	if upload {
		c.activeUploads.Add(-1)
		if status >= 200 && status < 300 {
			c.uploadSuccess.Add(1)
		}
	}
}

type StorageStats struct {
	ReservedBytes int64 `json:"reserved_bytes"`
	ExpiredFiles  int64 `json:"expired_files"`
}

func (c *Counters) Handler(storage func(context.Context) (StorageStats, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		snapshot, err := storage(ctx)
		if err != nil {
			http.Error(w, "metrics unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"requests_total":                 c.requests.Load(),
			"server_errors_total":            c.serverErrors.Load(),
			"request_duration_seconds_total": float64(c.requestDurationNanos.Load()) / float64(time.Second),
			"response_bytes_total":           c.responseBytes.Load(),
			"uploads_total":                  c.uploads.Load(),
			"uploads_success_total":          c.uploadSuccess.Load(),
			"uploads_active":                 c.activeUploads.Load(),
			"storage":                        snapshot,
		})
	})
}
