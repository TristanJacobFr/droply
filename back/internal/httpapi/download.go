package httpapi

import (
	"database/sql"
	"mime"
	"net/http"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/file"
	"github.com/gin-gonic/gin"
)

func (h Handler) getFile(c *gin.Context) (file.File, bool) {
	id, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file id"})
		return file.File{}, false
	}
	storedFile, err := h.files.GetFileByID(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return file.File{}, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to read file"})
		return file.File{}, false
	}
	return storedFile, true
}

func (h Handler) FileInfo(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	file, ok := h.getFile(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"name":      file.Name,
		"size":      len(file.Content),
		"expiresAt": file.ExpiresAt,
	})
}

func (h Handler) Download(c *gin.Context) {
	file, ok := h.getFile(c)
	if !ok {
		return
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, http.DetectContentType(file.Content), file.Content)
}
