// SQL bindings matching queries.sql and sqlc.yaml.

package sqlcgen

import "github.com/jackc/pgx/v5/pgtype"

type Workspace struct {
	ID          int64
	WorkspaceID string
	Name        string
	Status      string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

type WorkspaceProfile struct {
	ID          int64
	WorkspaceID string
	Objective   string
	Audience    string
	Scope       string
	Redlines    string
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}
