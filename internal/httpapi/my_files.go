package httpapi

import (
	"errors"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h Handler) MyFiles(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	session, err := c.Cookie("session")
	if err != nil || session == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	account, err := h.accounts.AccountBySession(c.Request.Context(), session)
	if errors.Is(err, identity.ErrInvalidSession) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to verify session"})
		return
	}
	files, err := h.files.ListByAuthorID(c.Request.Context(), account.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to list files"})
		return
	}
	c.JSON(http.StatusOK, files)
}
