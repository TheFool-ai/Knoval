package model

import "errors"

var (
	ErrNotFound          = errors.New("workspace not found")
	ErrInvalidName       = errors.New("workspace name must contain 1 to 128 valid characters after trimming")
	ErrWorkspaceArchived = errors.New("workspace is archived")
	ErrInvalidList       = errors.New("invalid workspace list options")
)
