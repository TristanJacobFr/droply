package middleware

import (
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
	"github.com/gin-gonic/gin"
)

const RequestIDHeader = "X-Request-ID"

func RequestLog(counters *metrics.Counters) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewV4().String()
		c.Header(RequestIDHeader, id)
		start := time.Now()
		upload := c.FullPath() == "/api/v1/upload" && c.Request.Method == http.MethodPost
		if counters != nil && upload {
			counters.BeginUpload()
		}
		c.Next()
		duration := time.Since(start)
		if counters != nil {
			counters.Observe(c.Writer.Status(), c.Writer.Size(), duration, upload)
		}
		// Route templates avoid logging OAuth query parameters or private file IDs.
		slog.InfoContext(c.Request.Context(), "http request",
			"request_id", id,
			"method", c.Request.Method,
			"route", c.FullPath(),
			"status", c.Writer.Status(),
			"bytes", c.Writer.Size(),
			"duration_ms", duration.Milliseconds(),
		)
	}
}

func Recover(c *gin.Context, recovered any) {
	slog.ErrorContext(c.Request.Context(), "HTTP handler panic", "request_id", c.Writer.Header().Get(RequestIDHeader))
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error", "code": "INTERNAL_ERROR"})
}
