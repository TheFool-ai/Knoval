package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"knova/backend/modules/workspace/api"
)

type workspaceHandler struct {
	service api.Service
	logger  *slog.Logger
}

func (h workspaceHandler) create(c *gin.Context) {
	var request nameRequest
	if !readJSON(c, &request) {
		return
	}
	w, err := h.service.Create(c.Request.Context(), api.CreateInput{Name: request.Name})
	h.writeWorkspace(c, http.StatusCreated, w, err)
}

func (h workspaceHandler) list(c *gin.Context) {
	limitQuery, hasLimit := c.GetQuery("limit")
	if !hasLimit {
		limitQuery = "20"
	}
	limit, limitErr := strconv.ParseInt(limitQuery, 10, 32)
	offset, offsetErr := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 32)
	status := api.Status(c.Query("status"))
	if limitErr != nil || offsetErr != nil || limit <= 0 || limit > 500 || offset < 0 {
		h.writeError(c, api.ErrInvalidList)
		return
	}
	switch status {
	case "":
		status = api.StatusActive
	case "all":
		status = ""
	case api.StatusActive, api.StatusArchived:
	default:
		h.writeError(c, api.ErrInvalidList)
		return
	}
	items, err := h.service.List(c.Request.Context(), api.ListInput{
		Status: status, Limit: int32(limit), Offset: int32(offset),
	})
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
	if !readJSON(c, &request) {
		return
	}
	w, err := h.service.Rename(c.Request.Context(), c.Param("workspace_id"), request.Name)
	h.writeWorkspace(c, http.StatusOK, w, err)
}

func (h workspaceHandler) updateProfile(c *gin.Context) {
	var request profilePatchRequest
	if !readJSON(c, &request) {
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

func readJSON[T any](c *gin.Context, target *T) bool {
	const maxBody = 1 << 20
	reader := http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
	defer reader.Close()
	decoder := json.NewDecoder(reader)
	var object *T
	err := decoder.Decode(&object)
	if err == nil && object != nil {
		err = decoder.Decode(new(json.RawMessage))
		if errors.Is(err, io.EOF) {
			*target = *object
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, errorResponse{Error: "request body too large"})
	} else {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid JSON request body"})
	}
	return false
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
