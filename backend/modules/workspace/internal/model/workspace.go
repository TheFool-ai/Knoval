package model

import "time"

type Workspace struct {
	WorkspaceID string
	Name        string
	Status      Status
	Profile
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
