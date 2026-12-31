package httpapi

import (
	"errors"
	"mime"
	"net/http"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

func fileID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_FILE_ID", "invalid file id")
		return uuid.Nil(), false
	}
	return id, true
}

func fileError(c *gin.Context, err error) {
	if errors.Is(err, files.ErrNotFound) || errors.Is(err, files.ErrExpired) {
		respondError(c, http.StatusNotFound, "FILE_NOT_FOUND", "file not found")
		return
	}
	internalError(c, err, "Unable to read file")
}

func (h *FileHandler) FileInfo(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, ok := fileID(c)
	if !ok {
		return
	}
	info, err := h.files.FileInfo(c.Request.Context(), id)
	if err != nil {
		fileError(c, err)
		return
	}
	account, authenticated := middleware.Principal(c)
	canDelete := authenticated && info.OwnerID != nil && *info.OwnerID == account.ID
	c.JSON(http.StatusOK, gin.H{
		"canDelete": canDelete,
		"name":      info.Name,
		"size":      info.Size,
		"author":    info.Author,
		"expiresAt": info.ExpiresAt,
	})
}

func (h *FileHandler) Download(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, ok := fileID(c)
	if !ok {
		return
	}
	file, err := h.files.GetFileByID(c.Request.Context(), id)
	if err != nil {
		fileError(c, err)
		return
	}
	defer file.Content.Close()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, file.Size, "application/octet-stream", file.Content, nil)
}
