package httpapi

import (
	"errors"
	"mime"
	"net/http"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/gin-gonic/gin"
)

func (h *FileHandler) getFile(c *gin.Context) (files.File, bool) {
	id, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file id"})
		return files.File{}, false
	}
	storedFile, err := h.files.GetFileByID(c.Request.Context(), id)
	if errors.Is(err, files.ErrNotFound) || errors.Is(err, files.ErrExpired) {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return files.File{}, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to read file"})
		return files.File{}, false
	}
	return storedFile, true
}

func (h *FileHandler) FileInfo(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	file, ok := h.getFile(c)
	if !ok {
		return
	}
	defer file.Content.Close()
	c.JSON(http.StatusOK, gin.H{
		"name":      file.Name,
		"size":      file.Size,
		"author":    file.Author,
		"expiresAt": file.ExpiresAt,
	})
}

func (h *FileHandler) Download(c *gin.Context) {
	file, ok := h.getFile(c)
	if !ok {
		return
	}
	defer file.Content.Close()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, file.Size, "application/octet-stream", file.Content, nil)
}
