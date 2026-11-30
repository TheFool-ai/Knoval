package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"knova/backend/modules/workspace/api"
)

type workspaceHandler struct {
	service api.Service
	logger  *slog.Logger
}

func (h workspaceHandler) create(c *gin.Context) {
	var request nameRequest
	if !bindJSON(c, &request, api.ErrInvalidName.Error()) {
		return
	}
	w, err := h.service.Create(c.Request.Context(), api.CreateInput{Name: request.Name})
	h.writeWorkspace(c, http.StatusCreated, w, err)
}

func (h workspaceHandler) list(c *gin.Context) {
	var query listWorkspacesQuery
	if !bindQuery(c, &query, api.ErrInvalidList.Error(), "limit", "offset") {
		return
	}
	input := api.ListInput{Status: api.Status(query.Status), Limit: 20}
	switch query.Status {
	case "":
		input.Status = api.StatusActive
	case "all":
		input.Status = ""
	}
	if query.Limit != nil {
		input.Limit = *query.Limit
	}
	if query.Offset != nil {
		input.Offset = *query.Offset
	}
	items, err := h.service.List(c.Request.Context(), input)
	if err != nil {
		h.writeError(c, err)
		return
	}
	body := make([]workspaceResponse, 0, len(items))
	for _, item := range items {
		body = append(body, response(item))
	}
	c.JSON(http.StatusOK, body)
}

func (h workspaceHandler) get(c *gin.Context) {
	w, err := h.service.Get(c.Request.Context(), c.Param("workspace_id"))
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) rename(c *gin.Context) {
	var request nameRequest
	if !bindJSON(c, &request, api.ErrInvalidName.Error()) {
		return
	}
	w, err := h.service.Rename(c.Request.Context(), c.Param("workspace_id"), request.Name)
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) updateProfile(c *gin.Context) {
	var request profilePatchRequest
	if !bindJSON(c, &request, invalidJSON) {
		return
	}
	w, err := h.service.UpdateProfile(c.Request.Context(), c.Param("workspace_id"), api.UpdateProfileInput(request))
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) archive(c *gin.Context) {
	w, err := h.service.Archive(c.Request.Context(), c.Param("workspace_id"))
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) restore(c *gin.Context) {
	w, err := h.service.Restore(c.Request.Context(), c.Param("workspace_id"))
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) writeWorkspace(c *gin.Context, status int, w api.Workspace, err error) {
	if err != nil {
		h.writeError(c, err)
		return
	}
	if status == http.StatusCreated {
		c.Header("Location", "/api/v1/workspaces/"+w.WorkspaceID)
	}
	c.JSON(status, response(w))
}

func (h workspaceHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, api.ErrInvalidName):
		c.JSON(http.StatusBadRequest, errorResponse{Error: api.ErrInvalidName.Error()})
	case errors.Is(err, api.ErrInvalidList):
		c.JSON(http.StatusBadRequest, errorResponse{Error: api.ErrInvalidList.Error()})
	case errors.Is(err, api.ErrNotFound):
		c.JSON(http.StatusNotFound, errorResponse{Error: api.ErrNotFound.Error()})
	case errors.Is(err, api.ErrWorkspaceArchived):
		c.JSON(http.StatusConflict, errorResponse{Error: api.ErrWorkspaceArchived.Error()})
	default:
		h.logger.ErrorContext(c.Request.Context(), "workspace request failed", "error", err)
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}
