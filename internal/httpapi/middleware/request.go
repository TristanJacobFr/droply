package middleware

import (
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
)

const RequestIDHeader = "X-Request-ID"

func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewV4().String()
		c.Header(RequestIDHeader, id)
		start := time.Now()
		c.Next()
		// Route templates avoid logging OAuth query parameters or private file IDs.
		slog.InfoContext(c.Request.Context(), "http request",
			"request_id", id,
			"method", c.Request.Method,
			"route", c.FullPath(),
			"status", c.Writer.Status(),
			"bytes", c.Writer.Size(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

func Recover(c *gin.Context, recovered any) {
	slog.ErrorContext(c.Request.Context(), "HTTP handler panic", "request_id", c.Writer.Header().Get(RequestIDHeader))
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error", "code": "INTERNAL_ERROR"})
}
