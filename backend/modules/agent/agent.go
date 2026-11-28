package agent

import (
	"context"
	"time"
)

// SessionStatus represents the lifecycle state of an agent execution session.
type SessionStatus string

const (
	SessionRunning      SessionStatus = "running"
	SessionWaitingHuman SessionStatus = "waiting_human"
	SessionCompleted    SessionStatus = "completed"
	SessionFailed       SessionStatus = "failed"
	SessionCancelled    SessionStatus = "cancelled"
)

// Session is the execution context for an agent run.
type Session struct {
	ID          string
	WorkspaceID string
	Role        string
	Status      SessionStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Event is an append-only audit record within a session.
type Event struct {
	SeqNo     int
	SessionID string
	Type      string
	Payload   map[string]any
	TraceID   string
	Timestamp time.Time
}

// EventLog defines append-only session event storage.
type EventLog interface {
	Append(ctx context.Context, sessionID, eventType, traceID string, payload map[string]any) (Event, error)
	List(ctx context.Context, sessionID string) ([]Event, error)
}

// Tool is a callable capability registered in a ToolRegistry.
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input map[string]any) (map[string]any, error)
}

// ToolRegistry manages named agent tools.
type ToolRegistry interface {
	Register(tool Tool) error
	Get(name string) (Tool, bool)
	List() []Tool
}

// ModelRouter routes LLM completion requests across model tiers.
type ModelRouter interface {
	Complete(ctx context.Context, req ModelRequest) (ModelResponse, error)
}

type ModelRequest struct {
	Tier         string
	SystemPrompt string
	UserPrompt   string
}

type ModelResponse struct {
	Model   string
	Content string
}

// DAGNode defines a task unit and its dependencies.
type DAGNode struct {
	ID   string
	Deps []string
	Run  func(ctx context.Context) error
}

// DAGRunner executes a task DAG respecting dependency order.
type DAGRunner interface {
	Execute(ctx context.Context, nodes []DAGNode) error
}
