package httpapi

import (
	"context"
	"net/http"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/admin"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
	"github.com/gin-gonic/gin"
)

type AdminFileService interface {
	ListAll(context.Context, files.PageRequest) (files.AdminPage, error)
	DeleteAny(context.Context, uuid.UUID) (bool, error)
}

type AdminOverview interface {
	Overview(context.Context) (admin.Overview, error)
}

type AdminHandler struct {
	files    AdminFileService
	overview AdminOverview
	counters *metrics.Counters
}

func (h *AdminHandler) Overview(c *gin.Context) {
	if h.overview == nil {
		respondError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "Service unavailable")
		return
	}
	overview, err := h.overview.Overview(c.Request.Context())
	if err != nil {
		internalError(c, err, "Unable to load service overview")
		return
	}
	c.JSON(http.StatusOK, struct {
		admin.Overview
		Runtime metrics.Snapshot `json:"runtime"`
	}{overview, h.counters.Snapshot()})
}

func (h *AdminHandler) ListFiles(c *gin.Context) {
	request, ok := pageRequest(c)
	if !ok {
		return
	}
	page, err := h.files.ListAll(c.Request.Context(), request)
	if err != nil {
		internalError(c, err, "Unable to list files")
		return
	}
	writePage(c, page.Files, page.Next)
}

func (h *AdminHandler) DeleteFile(c *gin.Context) {
	id, ok := fileID(c)
	if !ok {
		return
	}
	complete, err := h.files.DeleteAny(c.Request.Context(), id)
	deletionResponse(c, complete, err)
}
