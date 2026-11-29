package api

import "knova/backend/modules/workspace/internal/model"

var (
	ErrNotFound          = model.ErrNotFound
	ErrInvalidName       = model.ErrInvalidName
	ErrWorkspaceArchived = model.ErrWorkspaceArchived
	ErrInvalidList       = model.ErrInvalidList
)
