package workspace

import (
	"context"
	"time"
)

// ImpactPolicy defines how downstream artifacts react after an upstream publish.
type ImpactPolicy string

const (
	ImpactAutoDraft   ImpactPolicy = "auto_draft"
	ImpactMarkStale   ImpactPolicy = "mark_stale"
	ImpactHumanReview ImpactPolicy = "human_review"
)

// Boundary defines workspace domain scope and hard redlines.
type Boundary struct {
	IncludedTopics []string
	ExcludedTopics []string
	Redlines       []string
}

// PolicyConfig holds workspace governance policies.
type PolicyConfig struct {
	ImpactPolicy        ImpactPolicy
	DefaultConfirmModes map[string]string
}

// Workspace represents a domain-goal bounded knowledge space (no workspace-level version).
type Workspace struct {
	ID         string
	Name       string
	DomainGoal string
	Boundary   Boundary
	Policy     PolicyConfig
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SampleQuestion captures representative user questions (with reserved Phase 2 eval hooks).
type SampleQuestion struct {
	ID             string
	WorkspaceID    string
	Text           string
	ExpectedFocus  string
	Tags           []string
	PromotedToEval bool
	EvalCaseID     string
	CreatedAt      time.Time
}

// ScenarioProfile guides which knowledge forms and rules are active for a workspace.
type ScenarioProfile struct {
	ID             string
	WorkspaceID    string
	ProfileVersion int
	EnabledForms   []string
	Parameters     map[string]any
	Active         bool
	CreatedAt      time.Time
}

// Service defines the public contract for workspace management.
type Service interface {
	CreateWorkspace(ctx context.Context, ws Workspace) (Workspace, error)
	GetWorkspace(ctx context.Context, id string) (Workspace, error)
	AddSampleQuestion(ctx context.Context, q SampleQuestion) (SampleQuestion, error)
	ListSampleQuestions(ctx context.Context, workspaceID string) ([]SampleQuestion, error)
	SaveScenarioProfile(ctx context.Context, profile ScenarioProfile) (ScenarioProfile, error)
	GetActiveProfile(ctx context.Context, workspaceID string) (ScenarioProfile, error)
}
