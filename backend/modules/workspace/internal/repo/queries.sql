-- name: InsertWorkspace :one
INSERT INTO workspaces (
    workspace_id,
    name,
    status,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING workspace_id, name, status, created_at, updated_at;

-- name: InsertWorkspaceProfile :one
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
RETURNING workspace_id, objective, audience, scope, redlines, created_at, updated_at;

-- name: GetWorkspaceWithProfile :one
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
WHERE w.workspace_id = $1;

-- name: ListWorkspacesWithProfile :many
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
WHERE (sqlc.narg('status')::TEXT IS NULL OR w.status = sqlc.narg('status')::TEXT)
ORDER BY w.created_at DESC, w.id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateWorkspaceName :one
UPDATE workspaces
SET
    name = $2,
    updated_at = $3
WHERE workspace_id = $1
RETURNING workspace_id, name, status, created_at, updated_at;

-- name: UpdateWorkspaceStatus :one
UPDATE workspaces
SET
    status = $2,
    updated_at = $3
WHERE workspace_id = $1
RETURNING workspace_id, name, status, created_at, updated_at;

-- name: UpdateWorkspaceProfile :one
UPDATE workspace_profiles
SET
    objective  = COALESCE(sqlc.narg('objective')::TEXT, objective),
    audience   = COALESCE(sqlc.narg('audience')::TEXT, audience),
    scope      = COALESCE(sqlc.narg('scope')::TEXT, scope),
    redlines   = COALESCE(sqlc.narg('redlines')::TEXT, redlines),
    updated_at = $2
WHERE workspace_id = $1
RETURNING workspace_id, objective, audience, scope, redlines, created_at, updated_at;

-- name: TouchWorkspaceUpdatedAt :exec
UPDATE workspaces
SET updated_at = $2
WHERE workspace_id = $1;
