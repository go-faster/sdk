package app

import (
	"context"
	"slices"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.27.0"
	"go.uber.org/zap"

	"github.com/go-faster/sdk/audit"
	"github.com/go-faster/sdk/autologs"
	"github.com/go-faster/sdk/autometer"
	"github.com/go-faster/sdk/autotracer"
	"github.com/go-faster/sdk/zctx"
)

type options struct {
	zapConfig  zap.Config
	zapOptions []zap.Option
	zapTee     bool
	otelZap    bool
	// zapNestedTrace keeps the trace as a nested "ctx" object in otelzap mode.
	zapNestedTrace bool
	zapISO8601Time bool
	ctx            context.Context

	meterOptions    []autometer.Option
	tracerOptions   []autotracer.Option
	loggerOptions   []autologs.Option
	auditOptions    []audit.Option
	resourceOptions []resource.Option
	resourceFn      func(ctx context.Context) (*resource.Resource, error)
	modulePath      string
}

func (o *options) modifyZapConfig(cb func(*zap.Config)) {
	cb(&o.zapConfig)
}

func (o *options) buildLogger() *zap.Logger {
	zapOptions := o.zapOptions
	if o.otelZap && !o.zapNestedTrace {
		// Wrap the encoding core before autologs tees the OpenTelemetry bridge
		// next to it, so that the bridge still gets the context.
		zapOptions = append(slices.Clone(zapOptions), zap.WrapCore(zctx.FlatTraceCore))
	}
	lg, err := o.zapConfig.Build(zapOptions...)
	if err != nil {
		panic("failed to build zap logger: " + err.Error())
	}

	return lg
}

type optionFunc func(*options)

func (f optionFunc) apply(o *options) {
	f(o)
}

// Option is a functional option for the application.
type Option interface {
	apply(o *options)
}

// WithZapTee sets option to tee zap logs to stderr.
func WithZapTee(teeToStderr bool) Option {
	return optionFunc(func(o *options) {
		o.zapTee = teeToStderr
	})
}

// WithZapConfig sets the default zap config for the application.
func WithZapConfig(cfg zap.Config) Option {
	return optionFunc(func(o *options) {
		o.modifyZapConfig(func(c *zap.Config) {
			*c = cfg
		})
	})
}

// WithZapOptions sets additional zap logger options for the application.
func WithZapOptions(opts ...zap.Option) Option {
	return optionFunc(func(o *options) {
		o.zapOptions = opts
	})
}

// WithZapOpenTelemetry enables OpenTelemetry mode for zap.
// See [zctx.WithOpenTelemetryZap].
//
// Deprecated: enabled by default.
func WithZapOpenTelemetry() Option {
	return optionFunc(func(o *options) {
		o.otelZap = true
	})
}

// WithoutZapOpenTelemetry disables OpenTelemetry mode for zap.
func WithoutZapOpenTelemetry() Option {
	return optionFunc(func(o *options) {
		o.otelZap = false
	})
}

// WithZapNestedTraceContext keeps the trace of a record as a nested
// "ctx": {"trace_id": ..., "span_id": ...} object in otelzap mode, the format
// before top-level trace_id and span_id fields became the default.
func WithZapNestedTraceContext() Option {
	return optionFunc(func(o *options) {
		o.zapNestedTrace = true
	})
}

// WithZapISO8601Time writes the time of a record as an ISO8601 string instead
// of seconds since the epoch. Same as OTEL_ZAP_TIME=iso8601.
func WithZapISO8601Time() Option {
	return optionFunc(func(o *options) {
		o.zapISO8601Time = true
	})
}

// WithMeterOptions sets the default autometer options for the application.
func WithMeterOptions(opts ...autometer.Option) Option {
	return optionFunc(func(o *options) {
		o.meterOptions = opts
	})
}

// WithTracerOptions sets the default autotracer options for the application.
func WithTracerOptions(opts ...autotracer.Option) Option {
	return optionFunc(func(o *options) {
		o.tracerOptions = opts
	})
}

// WithAuditOptions sets the default audit options for the application.
func WithAuditOptions(opts ...audit.Option) Option {
	return optionFunc(func(o *options) {
		o.auditOptions = opts
	})
}

// WithResourceOptions replaces the default resource options.
//
// Use before [WithResource] or [WithServiceName] to override default resource options.
//
// Note that [resource.WithFromEnv] is always applied last regardless of given options,
// so OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES keep working.
func WithResourceOptions(opts ...resource.Option) Option {
	return optionFunc(func(o *options) {
		o.resourceOptions = opts
	})
}

// WithServiceName sets the default service name for the application.
//
// Overridden by OTEL_SERVICE_NAME or service.name from OTEL_RESOURCE_ATTRIBUTES.
func WithServiceName(name string) Option {
	return optionFunc(func(o *options) {
		o.resourceOptions = append(o.resourceOptions, resource.WithAttributes(semconv.ServiceName(name)))
	})
}

// WithServiceNamespace sets the default service namespace for the application.
//
// Overridden by service.namespace from OTEL_RESOURCE_ATTRIBUTES.
func WithServiceNamespace(namespace string) Option {
	return optionFunc(func(o *options) {
		o.resourceOptions = append(o.resourceOptions, resource.WithAttributes(semconv.ServiceNamespace(namespace)))
	})
}

// WithContext sets the base context for the application. Background context is used by default.
func WithContext(ctx context.Context) Option {
	return optionFunc(func(o *options) {
		o.ctx = ctx
	})
}

// WithResource sets the function that will be called to retrieve telemetry resource for application.
//
// Defaults to function that enables most common resource detectors.
func WithResource(fn func(ctx context.Context) (*resource.Resource, error)) Option {
	return optionFunc(func(o *options) {
		o.resourceFn = fn
	})
}

// WithModulePath sets the module path used to look up build version information
// (e.g. "github.com/go-faster/sdk"). If set, version info is logged on startup.
//
// See [cliversion.GetInfo].
func WithModulePath(modulePath string) Option {
	return optionFunc(func(o *options) {
		o.modulePath = modulePath
	})
}
