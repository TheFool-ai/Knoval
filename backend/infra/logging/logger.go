package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
)

type TraceContext struct {
	RequestID string
	TraceID   string
	SpanID    string
}

type traceKey struct{}

func WithTraceContext(ctx context.Context, trace TraceContext) context.Context {
	return context.WithValue(ctx, traceKey{}, trace)
}

func TraceFromContext(ctx context.Context) TraceContext {
	trace, _ := ctx.Value(traceKey{}).(TraceContext)
	return trace
}

func New(out io.Writer, format, level string) (*slog.Logger, error) {
	var minimum slog.Level
	if err := minimum.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}
	options := &slog.HandlerOptions{Level: minimum}
	var handler slog.Handler
	switch format {
	case "json":
		handler = slog.NewJSONHandler(out, options)
	case "text":
		handler = slog.NewTextHandler(out, options)
	default:
		return nil, fmt.Errorf("unsupported log format %q", format)
	}
	return slog.New(traceHandler{handler}), nil
}

type traceHandler struct{ slog.Handler }

func (h traceHandler) Handle(ctx context.Context, record slog.Record) error {
	trace := TraceFromContext(ctx)
	if trace.RequestID != "" {
		record.AddAttrs(slog.String("request_id", trace.RequestID))
	}
	if trace.TraceID != "" {
		record.AddAttrs(slog.String("trace_id", trace.TraceID))
	}
	if trace.SpanID != "" {
		record.AddAttrs(slog.String("span_id", trace.SpanID))
	}
	return h.Handler.Handle(ctx, record)
}

func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceHandler{h.Handler.WithAttrs(attrs)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{h.Handler.WithGroup(name)}
}
