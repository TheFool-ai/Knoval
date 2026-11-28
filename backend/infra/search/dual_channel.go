package search

import (
	"context"

	"knova/backend/modules/asset"
)

// QueryResult represents a search hit returned from a physically isolated index channel.
type QueryResult struct {
	WorkspaceID string
	ArtifactID  string
	VersionID   string
	ItemHash    string
	Snippet     string
}

// ChannelIndex binds full-text/regex search and materialization to a single IndexChannel (source or derived).
type ChannelIndex interface {
	asset.Materializer
	SearchFullText(ctx context.Context, workspaceID, query string) ([]QueryResult, error)
	SearchRegex(ctx context.Context, workspaceID, pattern string) ([]QueryResult, error)
}
