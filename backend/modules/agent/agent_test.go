package agent_test

import (
	"testing"

	"knova/backend/modules/agent"
)

func TestAgentContractSkeleton(t *testing.T) {
	var _ agent.EventLog
	var _ agent.ToolRegistry
	var _ agent.ModelRouter
	var _ agent.DAGRunner
}
