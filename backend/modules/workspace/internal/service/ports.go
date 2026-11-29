package service

import (
	"context"

	"knova/backend/modules/workspace/internal/model"
)

type ListOptions struct {
	Status model.Status
	Limit  int32
	Offset int32
}

type Repository interface {
	Create(context.Context, model.Workspace) (model.Workspace, error)
	// Load calls onRead for a successful authoritative read before releasing its read lock.
	Load(ctx context.Context, id string, onRead func(model.Workspace)) (model.Workspace, error)
	List(context.Context, ListOptions) ([]model.Workspace, error)
	// Update reads the current aggregate and applies the change atomically.
	Update(context.Context, string, func(*model.Workspace) error) (model.Workspace, error)
}

type Cache interface {
	Get(context.Context, string) (model.Workspace, bool)
	Set(context.Context, model.Workspace)
	Delete(context.Context, string)
}

type IDGenerator interface {
	NewID() (string, error)
}
