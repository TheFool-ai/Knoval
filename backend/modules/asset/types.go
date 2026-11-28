package asset

import (
	"errors"
	"time"
)

var (
	ErrNotFound                = errors.New("asset: not found")
	ErrDuplicateForm           = errors.New("asset: form type already registered")
	ErrUnknownForm             = errors.New("asset: form type not registered")
	ErrVersionConflict         = errors.New("asset: draft base version conflict")
	ErrArtifactLocked          = errors.New("asset: artifact is locked against publishing")
	ErrManualConfirmRequired   = errors.New("asset: manual confirmation required for auto publish")
	ErrIntentConstraintBlocked = errors.New("asset: active intent constraint conflict blocks auto publish")
	ErrRetractedContentBlocked = errors.New("asset: manifest matches previously retracted version")
	ErrPublishGateFailed       = errors.New("asset: publish gate check failed")
	ErrChannelMismatch         = errors.New("asset: index channel isolation violation")
	ErrInvalidState            = errors.New("asset: invalid state transition")
	ErrRedlineViolation        = errors.New("asset: redline policy violation")
)

// ConfirmMode governs whether an artifact can be published automatically by an Agent.
type ConfirmMode string

const (
	ConfirmAuto   ConfirmMode = "auto"
	ConfirmManual ConfirmMode = "manual"
	ConfirmLocked ConfirmMode = "locked"
)

// DefaultConfirmMode implements Phase 1 policy: only "fact" defaults to auto; all others default to manual.
func DefaultConfirmMode(formType string) ConfirmMode {
	if formType == "fact" {
		return ConfirmAuto
	}
	return ConfirmManual
}

// IndexChannel enforces physical isolation between verbatim source indexes and derived knowledge indexes.
type IndexChannel string

const (
	ChannelSource  IndexChannel = "source"
	ChannelDerived IndexChannel = "derived"
)

// VersionStatus tracks formal ArtifactVersion lifecycle.
type VersionStatus string

const (
	VersionPublished VersionStatus = "published"
	VersionRetracted VersionStatus = "retracted"
)

// ChangeSetStatus tracks atomic multi-artifact transaction lifecycle.
type ChangeSetStatus string

const (
	ChangeSetOpen       ChangeSetStatus = "open"
	ChangeSetCommitted  ChangeSetStatus = "committed"
	ChangeSetAborted    ChangeSetStatus = "aborted"
	ChangeSetRolledBack ChangeSetStatus = "rolled_back"
)

// DraftStatus tracks edit overlay lifecycle.
type DraftStatus string

const (
	DraftActive    DraftStatus = "active"
	DraftPublished DraftStatus = "published"
	DraftDiscarded DraftStatus = "discarded"
)

// ActorType identifies who initiated a ChangeSet.
type ActorType string

const (
	ActorHuman  ActorType = "human"
	ActorAgent  ActorType = "agent"
	ActorSystem ActorType = "system"
)

// Artifact represents a managed logical knowledge unit inside a workspace.
type Artifact struct {
	ID               string
	WorkspaceID      string
	FormType         string
	Title            string
	ConfirmMode      ConfirmMode
	IndexChannel     IndexChannel
	CurrentVersionID string
	Stale            bool
	Metadata         map[string]any
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ItemRevision is an immutable content-addressed unit keyed by NormalizedHash (SHA-256).
type ItemRevision struct {
	NormalizedHash string
	FormType       string
	ItemKey        string
	CanonicalJSON  []byte
	RawObjectURI   string
	CreatedAt      time.Time
}

// ManifestLayer groups ordered ItemRevision hashes into a logical layer.
type ManifestLayer struct {
	Name       string
	ItemHashes []string
}

// Manifest is the layered snapshot of an Artifact's contents.
type Manifest struct {
	Hash   string
	Layers []ManifestLayer
}

// ArtifactVersion is created ONLY on publish or rollback (never mutated in place).
type ArtifactVersion struct {
	ID              string
	ArtifactID      string
	WorkspaceID     string
	VersionNumber   int
	ChangeSetID     string
	ParentVersionID string
	Manifest        Manifest
	Status          VersionStatus
	RetractedReason string
	RetractedAt     *time.Time
	PublishedAt     time.Time
}

// Draft is the session edit overlay carrying BaseVersionID for optimistic concurrency detection.
type Draft struct {
	ID            string
	WorkspaceID   string
	ArtifactID    string
	SessionID     string
	BaseVersionID string
	Manifest      Manifest
	Status        DraftStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ChangeSet atomically commits or rolls back one or more artifact updates in a single local transaction.
type ChangeSet struct {
	ID                  string
	WorkspaceID         string
	SessionID           string
	ActorType           ActorType
	ActorID             string
	Status              ChangeSetStatus
	Summary             string
	RollbackOfChangeSet string
	VersionIDs          []string
	CommittedAt         *time.Time
	CreatedAt           time.Time
}

// LineageEdge binds an upstream ItemRevision hash to a downstream Artifact/ItemRevision.
type LineageEdge struct {
	ID               string
	WorkspaceID      string
	SourceArtifactID string
	SourceItemHash   string
	TargetArtifactID string
	TargetItemHash   string
	RelationType     string
	CreatedAt        time.Time
}

// IntentConstraint is a versioned control asset recording why a human asked an Agent to modify an artifact.
// Subsequent recompilations must obey active constraints; conflicts block auto-publish.
type IntentConstraint struct {
	ID             string
	WorkspaceID    string
	ArtifactID     string // optional: empty means workspace-wide
	ConstraintKey  string
	VersionNumber  int
	Rationale      string
	RuleExpression string
	ForbiddenToken string // simple deterministic rule hook for Phase 1 validation
	Active         bool
	CreatedBy      string
	CreatedAt      time.Time
}
