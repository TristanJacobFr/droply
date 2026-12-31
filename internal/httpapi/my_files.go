package httpapi

import (
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *FileHandler) MyFiles(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	account, _ := middleware.Principal(c)
	files, err := h.files.ListByAuthorID(c.Request.Context(), account.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to list files"})
		return
	}
	c.JSON(http.StatusOK, files)
}
