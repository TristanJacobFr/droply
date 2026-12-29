package httpapi

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (h Handler) Upload(c *gin.Context) {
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
	source, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "The server was unable to read the file",
		})
		return
	}
	defer source.Close()

	content, err := io.ReadAll(source)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "The server was unable to read the file",
		})
		return
	}

	fileId, err := h.files.RegisterNewFile(file.Filename, time.Now().Add(duration), content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to save file"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"fileId": fileId,
	})
}
