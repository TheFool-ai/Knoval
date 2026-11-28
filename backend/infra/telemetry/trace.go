package telemetry

import "context"

// TraceContext carries the mandatory observability dimensions specified in ops/observability.md.
type TraceContext struct {
	TraceID      string
	SpanID       string
	WorkspaceID  string
	SessionID    string
	ChangeSetID  string
	ArtifactID   string
	IndexChannel string
}

type ctxKey struct{}

func WithTraceContext(ctx context.Context, tc TraceContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, tc)
}

func FromContext(ctx context.Context) TraceContext {
	if v, ok := ctx.Value(ctxKey{}).(TraceContext); ok {
		return v
	}
	return TraceContext{}
}
