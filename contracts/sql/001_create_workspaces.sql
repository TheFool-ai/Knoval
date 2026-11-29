-- +goose Up
-- Workspace identity and lifecycle master table (no workspace-level version).
CREATE TABLE workspaces (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id TEXT        NOT NULL UNIQUE,
    name         TEXT        NOT NULL,
    status       TEXT        NOT NULL DEFAULT 'active'
                 CHECK (status IN ('active', 'archived')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_workspaces_status_created_at
    ON workspaces (status, created_at DESC);

-- Self-growing scenario profile stored 1:1 with workspaces; together they form the Workspace aggregate.
CREATE TABLE workspace_profiles (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id TEXT        NOT NULL UNIQUE
                 REFERENCES workspaces (workspace_id) ON DELETE CASCADE,
    objective    TEXT        NOT NULL DEFAULT '',
    audience     TEXT        NOT NULL DEFAULT '',
    scope        TEXT        NOT NULL DEFAULT '',
    redlines     TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS workspace_profiles;
DROP TABLE IF EXISTS workspaces;
