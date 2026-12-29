package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const maxUploadFileSize int64 = 2 << 30
const maxUploadRequestSize int64 = maxUploadFileSize + 1<<20

func (h Handler) Upload(c *gin.Context) {
	if c.Request.ContentLength > maxUploadRequestSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds the 2 GiB limit"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadRequestSize)
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds the 2 GiB limit"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload form"})
		}
		return
	}
	defer c.Request.MultipartForm.RemoveAll()

	duration := time.Hour
	switch c.PostForm("duration") {
	case "", "1h":
	case "24h":
		duration = 24 * time.Hour
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid duration"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "file is required",
		})
		return
	}
	if file.Size > maxUploadFileSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds the 2 GiB limit"})
		return
	}
	source, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "The server was unable to read the file",
		})
		return
	}
	defer source.Close()

	fileId, err := h.files.RegisterNewFile(file.Filename, time.Now().Add(duration), source)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to save file"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"fileId": fileId,
	})
}
