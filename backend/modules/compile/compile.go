package compile

import (
	"context"

	"knova/backend/modules/agent"
	"knova/backend/modules/asset"
	"knova/backend/modules/compile/forms/base/anchor"
	"knova/backend/modules/compile/forms/base/entity"
	"knova/backend/modules/compile/forms/base/fact"
	"knova/backend/modules/compile/forms/composite/graph"
	"knova/backend/modules/compile/forms/composite/sop"
	"knova/backend/modules/compile/forms/composite/timeline"
	"knova/backend/modules/compile/forms/composite/tree"
	"knova/backend/modules/compile/forms/composite/wiki"
	"knova/backend/modules/workspace"
)

// RegisterAllForms registers the 8 built-in base and composite form adapters.
func RegisterAllForms(reg asset.FormRegistry) error {
	adapters := []asset.TypeAdapter{
		anchor.NewAdapter(),
		fact.NewAdapter(),
		entity.NewAdapter(),
		tree.NewAdapter(),
		graph.NewAdapter(),
		timeline.NewAdapter(),
		wiki.NewAdapter(),
		sop.NewAdapter(),
	}
	for _, a := range adapters {
		if err := reg.RegisterAdapter(a); err != nil {
			return err
		}
	}
	return nil
}

// Orchestrator defines the compile planning, DAG execution, and lineage impact contract.
type Orchestrator interface {
	PlanScenarioProfile(ctx context.Context, workspaceID string) (workspace.ScenarioProfile, error)
	RunCompileDAG(ctx context.Context, workspaceID, sessionID string) error
	FollowUpstreamImpact(ctx context.Context, workspaceID, publishedArtifactID string) error
}

// Dependencies captures the allowed module contracts consumed by modules/compile (no infra).
type Dependencies struct {
	Workspaces workspace.Service
	Kernel     asset.Kernel
	DAG        agent.DAGRunner
	Events     agent.EventLog
	Router     agent.ModelRouter
}
