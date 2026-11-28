package asset

import (
	"context"
	"time"
)

// TypeAdapter plugs a knowledge form into the form-agnostic version kernel.
// Adding a new knowledge form only requires implementing TypeAdapter + Materializer.
type TypeAdapter interface {
	FormType() string
	DefaultConfirmMode() ConfirmMode
	IndexChannel() IndexChannel
	Canonicalize(raw []byte) ([]byte, error)
	Validate(canonical []byte) error
}

// FormRegistry stores registered TypeAdapters indexed by FormType.
type FormRegistry interface {
	RegisterAdapter(adapter TypeAdapter) error
	GetAdapter(formType string) (TypeAdapter, bool)
	ListForms() []string
}

// MaterializeEvent carries the current published logical state to physical search indexes.
type MaterializeEvent struct {
	WorkspaceID   string
	ChangeSetID   string
	Artifact      Artifact
	Version       ArtifactVersion
	ItemRevisions map[string]ItemRevision
}

// Materializer projects ONLY current published state into a physically isolated index channel.
type Materializer interface {
	Channel() IndexChannel
	Materialize(ctx context.Context, evt MaterializeEvent) error
	PurgeArtifact(ctx context.Context, workspaceID, artifactID string) error
}

// PublishGateContext supplies read-only context to Phase 2 PublishGate check chains.
type PublishGateContext struct {
	WorkspaceID string
	Artifact    Artifact
	Draft       Draft
	ActorType   ActorType
	Items       map[string]ItemRevision
}

// PublishGate is the reserved extension chain for rule checks, redline checks, and Phase 2 evaluations.
type PublishGate interface {
	Name() string
	Check(ctx context.Context, gc PublishGateContext) error
}

// PointInTimeReader is the reserved read-only consumption contract reconstructing workspace state at timestamp T.
type PointInTimeReader interface {
	SnapshotAt(ctx context.Context, workspaceID string, asOf time.Time) (map[string]ArtifactVersion, error)
}

// FeedbackSignal is the reserved Phase 2 reflow payload emitted by downstream consumers.
type FeedbackSignal struct {
	ID          string
	WorkspaceID string
	ArtifactID  string
	VersionID   string
	QueryText   string
	IssueKind   string
	Details     string
	CreatedAt   time.Time
}

// FeedbackSink is the reserved Phase 2 reflow inbox interface (export logs -> pending triage queue).
type FeedbackSink interface {
	Record(ctx context.Context, sig FeedbackSignal) error
}
