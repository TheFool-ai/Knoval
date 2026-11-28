package asset

import (
	"context"
	"time"
)

// CommitRequest specifies a batch of drafts to publish atomically as a ChangeSet.
type CommitRequest struct {
	ChangeSetID       string
	WorkspaceID       string
	SessionID         string
	ActorType         ActorType
	ActorID           string
	Summary           string
	DraftIDs          []string
	ExplicitHumanAuth bool
}

// Kernel defines the public contract of Knova's form-agnostic version kernel.
type Kernel interface {
	FormRegistry
	PointInTimeReader

	RegisterArtifact(ctx context.Context, art Artifact) (Artifact, error)
	GetArtifact(ctx context.Context, artifactID string) (Artifact, error)
	PutItemRevision(ctx context.Context, formType, itemKey string, raw []byte, rawObjectURI string) (ItemRevision, error)
	SaveDraft(ctx context.Context, draft Draft) (Draft, error)
	CommitChangeSet(ctx context.Context, req CommitRequest) (ChangeSet, []ArtifactVersion, error)
	RollbackChangeSet(ctx context.Context, targetChangeSetID, newChangeSetID, actorID, reason string) (ChangeSet, []ArtifactVersion, error)
	AddLineageEdge(ctx context.Context, edge LineageEdge) error
	ReverseImpact(ctx context.Context, workspaceID, sourceArtifactID string) ([]string, error)
	AddIntentConstraint(ctx context.Context, c IntentConstraint) (IntentConstraint, error)
	SnapshotAt(ctx context.Context, workspaceID string, asOf time.Time) (map[string]ArtifactVersion, error)
}
