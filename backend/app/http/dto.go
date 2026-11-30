package http

import (
	"time"

	"knova/backend/modules/workspace/api"
)

type nameRequest struct {
	Name string `json:"name" binding:"required,min=1,max=128"`
}

type listWorkspacesQuery struct {
	Status string `form:"status" binding:"omitempty,oneof=active archived all"`
	Limit  *int32 `form:"limit" binding:"omitempty,min=1,max=500"`
	Offset *int32 `form:"offset" binding:"omitempty,min=0"`
}

type profilePatchRequest struct {
	Objective *string `json:"objective"`
	Audience  *string `json:"audience"`
	Scope     *string `json:"scope"`
	Redlines  *string `json:"redlines"`
}

type workspaceResponse struct {
	WorkspaceID string          `json:"workspace_id"`
	Name        string          `json:"name"`
	Status      string          `json:"status"`
	Profile     profileResponse `json:"profile"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type profileResponse struct {
	Objective string `json:"objective"`
	Audience  string `json:"audience"`
	Scope     string `json:"scope"`
	Redlines  string `json:"redlines"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func response(w api.Workspace) workspaceResponse {
	return workspaceResponse{
		WorkspaceID: w.WorkspaceID, Name: w.Name, Status: string(w.Status),
		Profile: profileResponse(w.Profile), CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
	}
}
