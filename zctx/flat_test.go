package zctx

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func testSpanContext(t *testing.T) context.Context {
	t.Helper()
	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	require.NoError(t, err)
	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	require.NoError(t, err)
	return trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID, SpanID: spanID, TraceFlags: trace.FlagsSampled,
	}))
}

func TestFlatTraceCore(t *testing.T) {
	var buf bytes.Buffer
	jsonCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(&buf), zap.DebugLevel,
	)
	bridge, bridged := observer.New(zap.DebugLevel)
	// The way app.Run builds it: the encoding core wrapped, the bridge teed.
	lg := zap.New(FlatTraceCore(jsonCore)).WithOptions(zap.WrapCore(func(c zapcore.Core) zapcore.Core {
		return zapcore.NewTee(c, bridge)
	}))

	ctx := Base(WithOpenTelemetryZap(testSpanContext(t)), lg)
	From(ctx).Info("request", zap.Int("status", 200))

	var rec map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &rec), buf.String())
	require.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", rec["trace_id"])
	require.Equal(t, "00f067aa0ba902b7", rec["span_id"])
	require.NotContains(t, rec, "ctx")
	require.EqualValues(t, 200, rec["status"])

	all := bridged.All()
	require.Len(t, all, 1)
	var hasCtx bool
	for _, f := range all[0].Context {
		if _, ok := isContextField(f); ok {
			hasCtx = true
		}
	}
	require.True(t, hasCtx, "the bridge still gets the context")
}

func TestFlatTraceCoreNoSpan(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	zap.New(FlatTraceCore(core)).Info("x", zap.Reflect("ctx", context.Background()), zap.String("k", "v"))
	require.Equal(t, map[string]any{"k": "v"}, logs.All()[0].ContextMap())
}
