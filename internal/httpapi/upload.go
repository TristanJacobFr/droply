package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

const multipartOverhead int64 = 1 << 20

func (h *FileHandler) Upload(c *gin.Context) {
	select {
	case h.uploadSlots <- struct{}{}:
		defer func() { <-h.uploadSlots }()
	default:
		c.Header("Retry-After", "5")
		respondError(c, http.StatusTooManyRequests, "UPLOAD_BUSY", "Too many concurrent uploads")
		return
	}

	maxRequest := h.maxUploadBytes + multipartOverhead
	if c.Request.ContentLength > maxRequest {
		respondError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "file exceeds the upload limit")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequest)
	reader, err := c.Request.MultipartReader()
	if err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_FORM", "invalid upload form")
		return
	}

	ctx := c.Request.Context()
	var staged files.PendingUpload
	var hasFile, hasDuration bool
	var duration string
	// Any error after staging leaves the content unavailable and triggers compensation.
	defer func() {
		if hasFile {
			if err := h.files.AbortUpload(ctx, staged); err != nil {
				slog.ErrorContext(ctx, "upload cleanup failed", "error", err)
			}
		}
	}()

	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			uploadError(c, err, true)
			return
		}
		switch {
		case part.FormName() == "file" && part.FileName() != "":
			if hasFile {
				respondError(c, http.StatusBadRequest, "INVALID_FORM", "only one file is allowed")
				return
			}
			staged, err = h.files.StageUpload(ctx, part.FileName(), part)
			if err != nil {
				uploadError(c, err, false)
				return
			}
			hasFile = true
		case part.FormName() == "duration" && part.FileName() == "":
			if hasDuration {
				respondError(c, http.StatusBadRequest, "INVALID_FORM", "only one duration is allowed")
				return
			}
			value, err := io.ReadAll(io.LimitReader(part, 65))
			if err != nil {
				uploadError(c, err, true)
				return
			}
			if len(value) > 64 {
				respondError(c, http.StatusBadRequest, "INVALID_DURATION", "invalid duration")
				return
			}
			duration, hasDuration = string(value), true
		default:
			if _, err := io.Copy(io.Discard, part); err != nil {
				uploadError(c, err, true)
				return
			}
		}
	}
	if !hasFile {
		respondError(c, http.StatusBadRequest, "FILE_REQUIRED", "file is required")
		return
	}

	var authorID *string
	if account, ok := middleware.Principal(c); ok {
		authorID = &account.ID
	}
	id, err := h.files.CompleteUpload(ctx, staged, authorID, duration)
	if err != nil {
		uploadError(c, err, false)
		return
	}
	hasFile = false
	c.JSON(http.StatusOK, gin.H{"fileId": id})
}

func uploadError(c *gin.Context, err error, malformed bool) {
	var maxBytes *http.MaxBytesError
	var combined interface{ Unwrap() []error }
	if errors.As(err, &combined) && len(combined.Unwrap()) > 1 {
		slog.ErrorContext(c.Request.Context(), "upload compensation failed", "request_id", c.Writer.Header().Get(middleware.RequestIDHeader), "error", err)
	}
	switch {
	case errors.Is(err, files.ErrTooLarge), errors.As(err, &maxBytes):
		respondError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "file exceeds the upload limit")
	case errors.Is(err, files.ErrUploadExpired):
		respondError(c, http.StatusConflict, "UPLOAD_CANCELLED", "Upload cancelled or expired")
	case errors.Is(err, files.ErrQuotaExceeded):
		respondError(c, http.StatusInsufficientStorage, "STORAGE_QUOTA_EXCEEDED", "Storage quota exceeded")
	case errors.Is(err, files.ErrInvalidTTL):
		respondError(c, http.StatusBadRequest, "INVALID_DURATION", "invalid duration")
	case errors.Is(err, files.ErrInvalidName):
		respondError(c, http.StatusBadRequest, "INVALID_NAME", "invalid file name")
	case malformed, errors.Is(err, io.ErrUnexpectedEOF):
		respondError(c, http.StatusBadRequest, "INVALID_FORM", "invalid upload form")
	default:
		internalError(c, err, "Unable to save file")
	}
}
