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

-- name: GetWorkspaceWithProfile :one
SELECT
    w.workspace_id,
    w.name,
    w.status,
    w.created_at,
    w.updated_at,
    COALESCE(p.objective, '') AS objective,
    COALESCE(p.audience, '') AS audience,
    COALESCE(p.scope, '') AS scope,
    COALESCE(p.redlines, '') AS redlines
FROM workspaces AS w
LEFT JOIN workspace_profiles AS p ON p.workspace_id = w.workspace_id
WHERE w.workspace_id = $1;

-- name: ListWorkspacesWithProfile :many
SELECT
    w.workspace_id,
    w.name,
    w.status,
    w.created_at,
    w.updated_at,
    COALESCE(p.objective, '') AS objective,
    COALESCE(p.audience, '') AS audience,
    COALESCE(p.scope, '') AS scope,
    COALESCE(p.redlines, '') AS redlines
FROM workspaces AS w
LEFT JOIN workspace_profiles AS p ON p.workspace_id = w.workspace_id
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

-- name: UpsertWorkspaceProfile :one
INSERT INTO workspace_profiles (
    workspace_id,
    objective,
    audience,
    scope,
    redlines,
    created_at,
    updated_at
) VALUES (
    $1,
    COALESCE(sqlc.narg('objective')::TEXT, ''),
    COALESCE(sqlc.narg('audience')::TEXT, ''),
    COALESCE(sqlc.narg('scope')::TEXT, ''),
    COALESCE(sqlc.narg('redlines')::TEXT, ''),
    $2,
    $3
)
ON CONFLICT (workspace_id) DO UPDATE
SET
    objective = COALESCE(sqlc.narg('objective')::TEXT, workspace_profiles.objective),
    audience = COALESCE(sqlc.narg('audience')::TEXT, workspace_profiles.audience),
    scope = COALESCE(sqlc.narg('scope')::TEXT, workspace_profiles.scope),
    redlines = COALESCE(sqlc.narg('redlines')::TEXT, workspace_profiles.redlines),
    updated_at = $3
RETURNING workspace_id, objective, audience, scope, redlines, created_at, updated_at;

-- name: TouchWorkspaceUpdatedAt :exec
UPDATE workspaces
SET updated_at = $2
WHERE workspace_id = $1;
