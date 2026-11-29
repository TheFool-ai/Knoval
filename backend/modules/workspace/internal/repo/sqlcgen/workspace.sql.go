// SQL bindings matching queries.sql and sqlc.yaml.

package sqlcgen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const insertWorkspace = `-- name: InsertWorkspace :one
INSERT INTO workspaces (
    workspace_id,
    name,
    status,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING workspace_id, name, status, created_at, updated_at
`

type InsertWorkspaceParams struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

type InsertWorkspaceRow struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) InsertWorkspace(ctx context.Context, arg InsertWorkspaceParams) (InsertWorkspaceRow, error) {
	row := q.db.QueryRow(ctx, insertWorkspace, arg.WorkspaceID, arg.Name, arg.Status, arg.CreatedAt, arg.UpdatedAt)
	var item InsertWorkspaceRow
	err := row.Scan(&item.WorkspaceID, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

const insertWorkspaceProfile = `-- name: InsertWorkspaceProfile :one
INSERT INTO workspace_profiles (
    workspace_id,
    objective,
    audience,
    scope,
    redlines,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING workspace_id, objective, audience, scope, redlines, created_at, updated_at
`

type InsertWorkspaceProfileParams struct {
	WorkspaceID string
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

type InsertWorkspaceProfileRow struct {
	WorkspaceID string
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) InsertWorkspaceProfile(ctx context.Context, arg InsertWorkspaceProfileParams) (InsertWorkspaceProfileRow, error) {
	row := q.db.QueryRow(ctx, insertWorkspaceProfile, arg.WorkspaceID, arg.Objective, arg.Audience, arg.Scope, arg.Redlines, arg.CreatedAt, arg.UpdatedAt)
	var item InsertWorkspaceProfileRow
	err := row.Scan(&item.WorkspaceID, &item.Objective, &item.Audience, &item.Scope, &item.Redlines, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

const getWorkspaceWithProfile = `-- name: GetWorkspaceWithProfile :one
SELECT
    w.workspace_id,
    w.name,
    w.status,
    w.created_at,
    w.updated_at,
    p.objective,
    p.audience,
    p.scope,
    p.redlines
FROM workspaces AS w
JOIN workspace_profiles AS p ON p.workspace_id = w.workspace_id
WHERE w.workspace_id = $1
`

type GetWorkspaceWithProfileRow struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
}

func (q *Queries) GetWorkspaceWithProfile(ctx context.Context, workspaceID string) (GetWorkspaceWithProfileRow, error) {
	row := q.db.QueryRow(ctx, getWorkspaceWithProfile, workspaceID)
	var item GetWorkspaceWithProfileRow
	err := row.Scan(&item.WorkspaceID, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.Objective, &item.Audience, &item.Scope, &item.Redlines)
	return item, err
}

const listWorkspacesWithProfile = `-- name: ListWorkspacesWithProfile :many
SELECT
    w.workspace_id,
    w.name,
    w.status,
    w.created_at,
    w.updated_at,
    p.objective,
    p.audience,
    p.scope,
    p.redlines
FROM workspaces AS w
JOIN workspace_profiles AS p ON p.workspace_id = w.workspace_id
WHERE ($3::TEXT IS NULL OR w.status = $3::TEXT)
ORDER BY w.created_at DESC, w.id DESC
LIMIT $1 OFFSET $2
`

type ListWorkspacesWithProfileParams struct {
	Limit  int32
	Offset int32
	Status pgtype.Text
}

type ListWorkspacesWithProfileRow struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
}

func (q *Queries) ListWorkspacesWithProfile(ctx context.Context, arg ListWorkspacesWithProfileParams) ([]ListWorkspacesWithProfileRow, error) {
	rows, err := q.db.Query(ctx, listWorkspacesWithProfile, arg.Limit, arg.Offset, arg.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListWorkspacesWithProfileRow{}
	for rows.Next() {
		var item ListWorkspacesWithProfileRow
		if err := rows.Scan(&item.WorkspaceID, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.Objective, &item.Audience, &item.Scope, &item.Redlines); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

const updateWorkspaceName = `-- name: UpdateWorkspaceName :one
UPDATE workspaces
SET
    name = $2,
    updated_at = $3
WHERE workspace_id = $1
RETURNING workspace_id, name, status, created_at, updated_at
`

type UpdateWorkspaceNameParams struct {
	WorkspaceID string
	Name        string
	UpdatedAt   pgtype.Timestamptz
}

type UpdateWorkspaceNameRow struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) UpdateWorkspaceName(ctx context.Context, arg UpdateWorkspaceNameParams) (UpdateWorkspaceNameRow, error) {
	row := q.db.QueryRow(ctx, updateWorkspaceName, arg.WorkspaceID, arg.Name, arg.UpdatedAt)
	var item UpdateWorkspaceNameRow
	err := row.Scan(&item.WorkspaceID, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

const updateWorkspaceStatus = `-- name: UpdateWorkspaceStatus :one
UPDATE workspaces
SET
    status = $2,
    updated_at = $3
WHERE workspace_id = $1
RETURNING workspace_id, name, status, created_at, updated_at
`

type UpdateWorkspaceStatusParams struct {
	WorkspaceID string
	Status      string
	UpdatedAt   pgtype.Timestamptz
}

type UpdateWorkspaceStatusRow struct {
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) UpdateWorkspaceStatus(ctx context.Context, arg UpdateWorkspaceStatusParams) (UpdateWorkspaceStatusRow, error) {
	row := q.db.QueryRow(ctx, updateWorkspaceStatus, arg.WorkspaceID, arg.Status, arg.UpdatedAt)
	var item UpdateWorkspaceStatusRow
	err := row.Scan(&item.WorkspaceID, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

const updateWorkspaceProfile = `-- name: UpdateWorkspaceProfile :one
UPDATE workspace_profiles
SET
    objective  = COALESCE($3::TEXT, objective),
    audience   = COALESCE($4::TEXT, audience),
    scope      = COALESCE($5::TEXT, scope),
    redlines   = COALESCE($6::TEXT, redlines),
    updated_at = $2
WHERE workspace_id = $1
RETURNING workspace_id, objective, audience, scope, redlines, created_at, updated_at
`

type UpdateWorkspaceProfileParams struct {
	WorkspaceID string
	UpdatedAt   pgtype.Timestamptz
	Objective   pgtype.Text
	Audience    pgtype.Text
	Scope       pgtype.Text
	Redlines    pgtype.Text
}

type UpdateWorkspaceProfileRow struct {
	WorkspaceID string
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) UpdateWorkspaceProfile(ctx context.Context, arg UpdateWorkspaceProfileParams) (UpdateWorkspaceProfileRow, error) {
	row := q.db.QueryRow(ctx, updateWorkspaceProfile, arg.WorkspaceID, arg.UpdatedAt, arg.Objective, arg.Audience, arg.Scope, arg.Redlines)
	var item UpdateWorkspaceProfileRow
	err := row.Scan(&item.WorkspaceID, &item.Objective, &item.Audience, &item.Scope, &item.Redlines, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

const touchWorkspaceUpdatedAt = `-- name: TouchWorkspaceUpdatedAt :exec
UPDATE workspaces
SET updated_at = $2
WHERE workspace_id = $1
`

type TouchWorkspaceUpdatedAtParams struct {
	WorkspaceID string
	UpdatedAt   pgtype.Timestamptz
}

func (q *Queries) TouchWorkspaceUpdatedAt(ctx context.Context, arg TouchWorkspaceUpdatedAtParams) error {
	_, err := q.db.Exec(ctx, touchWorkspaceUpdatedAt, arg.WorkspaceID, arg.UpdatedAt)
	return err
}
