package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

func (h *FileHandler) MyFiles(c *gin.Context) {
	account, _ := middleware.Principal(c)
	request, ok := pageRequest(c)
	if !ok {
		return
	}
	page, err := h.files.ListByAuthorID(c.Request.Context(), account.ID, request)
	if err != nil {
		internalError(c, err, "Unable to list files")
		return
	}
	writePage(c, page.Files, page.Next)
}

func pageRequest(c *gin.Context) (files.PageRequest, bool) {
	var request files.PageRequest
	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > files.MaxPageSize {
			respondError(c, http.StatusBadRequest, "INVALID_PAGE_SIZE", "invalid page limit")
			return files.PageRequest{}, false
		}
		request.Limit = limit
	}
	if raw := c.Query("cursor"); raw != "" {
		cursor, err := decodeCursor(raw)
		if err != nil {
			respondError(c, http.StatusBadRequest, "INVALID_CURSOR", "invalid cursor")
			return files.PageRequest{}, false
		}
		request.Before = cursor
	}
	return request, true
}

func writePage(c *gin.Context, entries any, next *files.Cursor) {
	if next != nil {
		cursor, _ := json.Marshal(next)
		c.Header("X-Next-Cursor", base64.RawURLEncoding.EncodeToString(cursor))
	}
	c.JSON(http.StatusOK, entries)
}

func decodeCursor(raw string) (*files.Cursor, error) {
	if len(raw) > 256 {
		return nil, errors.New("cursor too long")
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	var cursor files.Cursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, err
	}
	if cursor.ID == uuid.Nil() || cursor.ExpiresAt.Equal(time.Time{}) {
		return nil, errors.New("empty cursor")
	}
	return &cursor, nil
}
