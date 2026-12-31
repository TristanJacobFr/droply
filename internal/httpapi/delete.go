package httpapi

import (
	"errors"
	"net/http"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

func (h *FileHandler) DeleteOwned(c *gin.Context) {
	id, ok := fileID(c)
	if !ok {
		return
	}
	account, _ := middleware.Principal(c)
	complete, err := h.files.DeleteOwned(c.Request.Context(), id, account.ID)
	deletionResponse(c, complete, err)
}

func deletionResponse(c *gin.Context, complete bool, err error) {
	if errors.Is(err, files.ErrNotFound) {
		respondError(c, http.StatusNotFound, "FILE_NOT_FOUND", "file not found")
		return
	}
	if err != nil {
		internalError(c, err, "Unable to delete file")
		return
	}
	if !complete {
		c.JSON(http.StatusAccepted, gin.H{"status": "deleting"})
		return
	}
	c.Status(http.StatusNoContent)
}
