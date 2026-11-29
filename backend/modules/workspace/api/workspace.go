package api

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"knova/backend/infra/cache"
	"knova/backend/infra/db/postgres"
	"knova/backend/modules/workspace/internal/model"
	"knova/backend/modules/workspace/internal/repo"
	"knova/backend/modules/workspace/internal/service"
)

type Service interface {
	Create(context.Context, CreateInput) (Workspace, error)
	Get(context.Context, string) (Workspace, error)
	List(context.Context, ListInput) ([]Workspace, error)
	Rename(context.Context, string, string) (Workspace, error)
	UpdateProfile(context.Context, string, UpdateProfileInput) (Workspace, error)
	Archive(context.Context, string) (Workspace, error)
	Restore(context.Context, string) (Workspace, error)
}

type facade struct{ service *service.Service }

func NewService(pool *pgxpool.Pool, txMgr *postgres.TxManager, cache cache.Cache, cacheTTL time.Duration) Service {
	return &facade{service.New(repo.New(pool, txMgr), repo.NewCache(cache, cacheTTL, txMgr), &service.TimeOrderedIDs{})}
}

func (f *facade) Create(ctx context.Context, input CreateInput) (Workspace, error) {
	return view(f.service.Create(ctx, input.Name))
}

func (f *facade) Get(ctx context.Context, id string) (Workspace, error) {
	return view(f.service.Get(ctx, id))
}

func (f *facade) List(ctx context.Context, input ListInput) ([]Workspace, error) {
	rows, err := f.service.List(ctx, service.ListOptions{
		Status: model.Status(input.Status), Limit: input.Limit, Offset: input.Offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Workspace, 0, len(rows))
	for _, row := range rows {
		items = append(items, workspaceView(row))
	}
	return items, nil
}

func (f *facade) Rename(ctx context.Context, id, name string) (Workspace, error) {
	return view(f.service.Rename(ctx, id, name))
}

func (f *facade) UpdateProfile(ctx context.Context, id string, input UpdateProfileInput) (Workspace, error) {
	return view(f.service.UpdateProfile(ctx, id, model.ProfilePatch(input)))
}

func (f *facade) Archive(ctx context.Context, id string) (Workspace, error) {
	return view(f.service.Archive(ctx, id))
}

func (f *facade) Restore(ctx context.Context, id string) (Workspace, error) {
	return view(f.service.Restore(ctx, id))
}

func view(w model.Workspace, err error) (Workspace, error) {
	if err != nil {
		return Workspace{}, err
	}
	return workspaceView(w), nil
}

func workspaceView(w model.Workspace) Workspace {
	return Workspace{
		WorkspaceID: w.WorkspaceID, Name: w.Name, Status: Status(w.Status),
		Profile: Profile(w.Profile), CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
	}
}
