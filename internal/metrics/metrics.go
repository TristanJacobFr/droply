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

type Snapshot struct {
	RequestsTotal               uint64  `json:"requests_total"`
	ServerErrorsTotal           uint64  `json:"server_errors_total"`
	RequestDurationSecondsTotal float64 `json:"request_duration_seconds_total"`
	ResponseBytesTotal          uint64  `json:"response_bytes_total"`
	UploadsTotal                uint64  `json:"uploads_total"`
	UploadsSuccessTotal         uint64  `json:"uploads_success_total"`
	UploadsActive               int64   `json:"uploads_active"`
}

func (c *Counters) Snapshot() Snapshot {
	if c == nil {
		return Snapshot{}
	}
	return Snapshot{
		RequestsTotal: c.requests.Load(), ServerErrorsTotal: c.serverErrors.Load(),
		RequestDurationSecondsTotal: float64(c.requestDurationNanos.Load()) / float64(time.Second),
		ResponseBytesTotal:          c.responseBytes.Load(), UploadsTotal: c.uploads.Load(),
		UploadsSuccessTotal: c.uploadSuccess.Load(), UploadsActive: c.activeUploads.Load(),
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
		_ = json.NewEncoder(w).Encode(struct {
			Snapshot
			Storage StorageStats `json:"storage"`
		}{c.Snapshot(), snapshot})
	})
}
