package api

import "time"

type Status string

const (
	StatusActive Status = "active"
	StatusArchived Status = "archived"
)

type Workspace struct {
	WorkspaceID string
	Name        string
	Status      Status
	Profile     Profile
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Profile struct {
	Objective string
	Audience  string
	Scope     string
	Redlines  string
}

type CreateInput struct {
	Name string
}

type ListInput struct {
	Status Status
	Limit  int32
	Offset int32
}

type UpdateProfileInput struct {
	Objective *string
	Audience  *string
	Scope     *string
	Redlines  *string
}
