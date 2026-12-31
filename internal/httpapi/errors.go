package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

// Keep the original error string for existing API clients, and add a stable code.
func respondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": message, "code": code})
}

func internalError(c *gin.Context, err error, message string) {
	slog.ErrorContext(c.Request.Context(), message, "request_id", c.Writer.Header().Get(middleware.RequestIDHeader), "error", err)
	respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", message)
}
