package orchestrator

import "knova/backend/modules/workspace/api"

// Workspace exposes the workspace use cases to the application. Each currently
// delegates to one module, with no cross-module coordination required.
type Workspace struct{ api.Service }

func NewWorkspace(service api.Service) *Workspace {
	return &Workspace{Service: service}
}
