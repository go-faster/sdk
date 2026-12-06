package zctx

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// FlatTraceCore wraps a core so that a context field, which zctx attaches in
// otelzap mode (see [WithOpenTelemetryZap]), is written as top-level trace_id
// and span_id fields instead of a nested "ctx" object. A context without a
// valid span leaves no field.
//
// Wrap only the core that encodes records, e.g. the JSON one: the OpenTelemetry
// log bridge, teed next to it, still needs the context to set the trace of the
// record.
func FlatTraceCore(core zapcore.Core) zapcore.Core {
	return flatCore{Core: core}
}

type flatCore struct {
	zapcore.Core
}

func (c flatCore) With(fields []zapcore.Field) zapcore.Core {
	return flatCore{Core: c.Core.With(flattenTrace(fields))}
}

func (c flatCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c flatCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	return c.Core.Write(ent, flattenTrace(fields))
}

func isContextField(f zapcore.Field) (context.Context, bool) {
	if f.Type != zapcore.ReflectType {
		return nil, false
	}
	ctx, ok := f.Interface.(context.Context)
	return ctx, ok
}

// flattenTrace replaces context fields with the trace fields of their span,
// copying fields only when there is something to replace.
func flattenTrace(fields []zapcore.Field) []zapcore.Field {
	idx := -1
	for i, f := range fields {
		if _, ok := isContextField(f); ok {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fields
	}

	out := make([]zapcore.Field, 0, len(fields)+1)
	out = append(out, fields[:idx]...)
	for _, f := range fields[idx:] {
		ctx, ok := isContextField(f)
		if !ok {
			out = append(out, f)
			continue
		}
		if s := trace.SpanContextFromContext(ctx); s.IsValid() {
			out = append(out,
				zap.String("span_id", s.SpanID().String()),
				zap.String("trace_id", s.TraceID().String()),
			)
		}
	}
	return out
}
