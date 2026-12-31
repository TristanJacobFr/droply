package metrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMetricsSnapshot(t *testing.T) {
	counters := &Counters{}
	counters.BeginUpload()
	counters.Observe(200, 25, time.Second, true)
	counters.Observe(500, 5, time.Second, false)
	response := httptest.NewRecorder()
	counters.Handler(func(context.Context) (StorageStats, error) {
		return StorageStats{ReservedBytes: 42, ExpiredFiles: 2}, nil
	}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]float64{"requests_total": 2, "server_errors_total": 1, "response_bytes_total": 30, "uploads_total": 1, "uploads_success_total": 1, "uploads_active": 0, "request_duration_seconds_total": 2} {
		if result[key] != want {
			t.Fatalf("%s=%v want %v", key, result[key], want)
		}
	}
	storage, ok := result["storage"].(map[string]any)
	if !ok || storage["reserved_bytes"] != float64(42) || storage["expired_files"] != float64(2) {
		t.Fatalf("storage=%v", storage)
	}
}
