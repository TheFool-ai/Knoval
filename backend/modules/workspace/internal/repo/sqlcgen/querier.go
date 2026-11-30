// SQL bindings matching queries.sql and sqlc.yaml.

package sqlcgen

import "context"

type Querier interface {
	InsertWorkspace(ctx context.Context, arg InsertWorkspaceParams) (InsertWorkspaceRow, error)
	GetWorkspaceWithProfile(ctx context.Context, workspaceID string) (GetWorkspaceWithProfileRow, error)
	ListWorkspacesWithProfile(ctx context.Context, arg ListWorkspacesWithProfileParams) ([]ListWorkspacesWithProfileRow, error)
	UpdateWorkspaceName(ctx context.Context, arg UpdateWorkspaceNameParams) (UpdateWorkspaceNameRow, error)
	UpdateWorkspaceStatus(ctx context.Context, arg UpdateWorkspaceStatusParams) (UpdateWorkspaceStatusRow, error)
	UpsertWorkspaceProfile(ctx context.Context, arg UpsertWorkspaceProfileParams) (UpsertWorkspaceProfileRow, error)
	TouchWorkspaceUpdatedAt(ctx context.Context, arg TouchWorkspaceUpdatedAtParams) error
}

var _ Querier = (*Queries)(nil)
