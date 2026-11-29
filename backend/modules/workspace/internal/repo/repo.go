package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"knova/backend/infra/db/postgres"
	"knova/backend/modules/workspace/internal/model"
	"knova/backend/modules/workspace/internal/repo/sqlcgen"
	"knova/backend/modules/workspace/internal/service"
)

type Repository struct {
	pool *pgxpool.Pool
	txs  *postgres.TxManager
}

var _ service.Repository = (*Repository)(nil)

func New(pool *pgxpool.Pool, txs *postgres.TxManager) *Repository {
	return &Repository{pool: pool, txs: txs}
}

func (r *Repository) queries(ctx context.Context) *sqlcgen.Queries {
	return sqlcgen.New(postgres.FromContext(ctx, r.pool))
}

func (r *Repository) Create(ctx context.Context, w model.Workspace) (model.Workspace, error) {
	var created model.Workspace
	err := r.txs.WithinTx(ctx, func(ctx context.Context) error {
		q := r.queries(ctx)
		master, err := q.InsertWorkspace(ctx, sqlcgen.InsertWorkspaceParams{
			WorkspaceID: w.WorkspaceID, Name: w.Name, Status: string(w.Status),
			CreatedAt: timestamp(w.CreatedAt), UpdatedAt: timestamp(w.UpdatedAt),
		})
		if err != nil {
			return fmt.Errorf("insert workspace: %w", err)
		}
		profile, err := q.InsertWorkspaceProfile(ctx, sqlcgen.InsertWorkspaceProfileParams{
			WorkspaceID: master.WorkspaceID, Objective: w.Objective, Audience: w.Audience,
			Scope: w.Scope, Redlines: w.Redlines, CreatedAt: master.CreatedAt, UpdatedAt: master.UpdatedAt,
		})
		if err != nil {
			return fmt.Errorf("insert workspace profile: %w", err)
		}
		created = aggregate(sqlcgen.GetWorkspaceWithProfileRow{
			WorkspaceID: master.WorkspaceID, Name: master.Name, Status: master.Status,
			CreatedAt: master.CreatedAt, UpdatedAt: master.UpdatedAt, Objective: profile.Objective,
			Audience: profile.Audience, Scope: profile.Scope, Redlines: profile.Redlines,
		})
		return nil
	})
	if err != nil {
		return model.Workspace{}, err
	}
	return created, nil
}

// Load holds a shared lock while filling the cache so a concurrent mutation
// cannot commit and invalidate the key before an older snapshot is cached.
func (r *Repository) Load(ctx context.Context, id string, onRead func(model.Workspace)) (model.Workspace, error) {
	if r.txs.InTransaction(ctx) {
		return r.get(ctx, id)
	}
	var w model.Workspace
	err := r.txs.WithinTx(ctx, func(ctx context.Context) error {
		const lock = "SELECT workspace_id FROM workspaces WHERE workspace_id = $1 FOR SHARE"
		var lockedID string
		if err := postgres.FromContext(ctx, r.pool).QueryRow(ctx, lock, id).Scan(&lockedID); err != nil {
			return queryError("lock workspace for reading", err)
		}
		var err error
		w, err = r.get(ctx, lockedID)
		if err == nil {
			onRead(w)
		}
		return err
	})
	if err != nil {
		return model.Workspace{}, err
	}
	return w, nil
}

func (r *Repository) get(ctx context.Context, id string) (model.Workspace, error) {
	row, err := r.queries(ctx).GetWorkspaceWithProfile(ctx, id)
	if err != nil {
		return model.Workspace{}, queryError("get workspace", err)
	}
	return aggregate(row), nil
}

func (r *Repository) List(ctx context.Context, options service.ListOptions) ([]model.Workspace, error) {
	rows, err := r.queries(ctx).ListWorkspacesWithProfile(ctx, sqlcgen.ListWorkspacesWithProfileParams{
		Limit: options.Limit, Offset: options.Offset,
		Status: pgtype.Text{String: string(options.Status), Valid: options.Status != ""},
	})
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	workspaces := make([]model.Workspace, 0, len(rows))
	for _, row := range rows {
		workspaces = append(workspaces, aggregate(sqlcgen.GetWorkspaceWithProfileRow(row)))
	}
	return workspaces, nil
}

func (r *Repository) Update(ctx context.Context, id string, change func(*model.Workspace) error) (model.Workspace, error) {
	var updated model.Workspace
	err := r.txs.WithinTx(ctx, func(ctx context.Context) error {
		// Serialize changes to both tables on the aggregate root.
		const lock = "SELECT workspace_id FROM workspaces WHERE workspace_id = $1 FOR UPDATE"
		var lockedID string
		if err := postgres.FromContext(ctx, r.pool).QueryRow(ctx, lock, id).Scan(&lockedID); err != nil {
			return queryError("lock workspace", err)
		}
		current, err := r.get(ctx, lockedID)
		if err != nil {
			return err
		}
		updated = current
		if err := change(&updated); err != nil {
			return err
		}
		if current == updated {
			return nil
		}
		if err := persistChanges(ctx, r.queries(ctx), current, updated); err != nil {
			return err
		}
		updated, err = r.get(ctx, lockedID)
		return err
	})
	if err != nil {
		return model.Workspace{}, err
	}
	return updated, nil
}

func persistChanges(ctx context.Context, q *sqlcgen.Queries, current, updated model.Workspace) error {
	id := current.WorkspaceID
	now := time.Now().UTC().Truncate(time.Microsecond)
	if !now.After(current.UpdatedAt) {
		now = current.UpdatedAt.Add(time.Microsecond)
	}
	at := timestamp(now)
	if updated.Name != current.Name {
		if _, err := q.UpdateWorkspaceName(ctx, sqlcgen.UpdateWorkspaceNameParams{
			WorkspaceID: id, Name: updated.Name, UpdatedAt: at,
		}); err != nil {
			return fmt.Errorf("update workspace name: %w", err)
		}
	}
	if updated.Status != current.Status {
		if _, err := q.UpdateWorkspaceStatus(ctx, sqlcgen.UpdateWorkspaceStatusParams{
			WorkspaceID: id, Status: string(updated.Status), UpdatedAt: at,
		}); err != nil {
			return fmt.Errorf("update workspace status: %w", err)
		}
	}
	if updated.Profile != current.Profile {
		if _, err := q.UpdateWorkspaceProfile(ctx, sqlcgen.UpdateWorkspaceProfileParams{
			WorkspaceID: id, UpdatedAt: at,
			Objective: changedText(current.Objective, updated.Objective),
			Audience: changedText(current.Audience, updated.Audience),
			Scope: changedText(current.Scope, updated.Scope),
			Redlines: changedText(current.Redlines, updated.Redlines),
		}); err != nil {
			return fmt.Errorf("update workspace profile: %w", err)
		}
		if err := q.TouchWorkspaceUpdatedAt(ctx, sqlcgen.TouchWorkspaceUpdatedAtParams{
			WorkspaceID: id, UpdatedAt: at,
		}); err != nil {
			return fmt.Errorf("touch workspace: %w", err)
		}
	}
	return nil
}

func timestamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func changedText(before, after string) pgtype.Text {
	return pgtype.Text{String: after, Valid: before != after}
}

func queryError(operation string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrNotFound
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func aggregate(row sqlcgen.GetWorkspaceWithProfileRow) model.Workspace {
	return model.Workspace{
		WorkspaceID: row.WorkspaceID, Name: row.Name, Status: model.Status(row.Status),
		CreatedAt: row.CreatedAt.Time.UTC(), UpdatedAt: row.UpdatedAt.Time.UTC(),
		Profile: model.Profile{Objective: row.Objective, Audience: row.Audience, Scope: row.Scope, Redlines: row.Redlines},
	}
}
