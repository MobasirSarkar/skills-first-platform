// Package telemetry configures OpenTelemetry traces and metrics for a service.
// Call Init at service startup; the returned ShutdownFunc must be deferred.
package telemetry

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultExportTimeout  = 10 * time.Second
	defaultShutdownTimeout = 5 * time.Second
)

// Config holds telemetry settings.
type Config struct {
	ServiceName    string
	ServiceVersion string
	OTelEndpoint   string // OTLP gRPC endpoint without scheme, e.g. "otel-collector:4317"
	Development    bool
}

// ShutdownFunc flushes and closes all telemetry providers.
// Must be called before process exit to ensure spans/metrics are exported.
type ShutdownFunc func(context.Context) error

// Init configures the global OTel tracer and meter providers.
// Returns a ShutdownFunc that must be deferred.
func Init(ctx context.Context, cfg Config) (ShutdownFunc, error) {
	if cfg.ServiceName == "" {
		return nil, fmt.Errorf("telemetry.Init: ServiceName must not be empty")
	}
	if cfg.OTelEndpoint == "" {
		return nil, fmt.Errorf("telemetry.Init: OTelEndpoint must not be empty")
	}

	res, err := newResource(cfg)
	if err != nil {
		return nil, fmt.Errorf("telemetry.Init: create resource: %w", err)
	}

	conn, err := grpc.NewClient(cfg.OTelEndpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry.Init: dial OTLP endpoint %q: %w", cfg.OTelEndpoint, err)
	}

	tracerShutdown, err := initTracer(ctx, res, conn)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("telemetry.Init: init tracer: %w", err)
	}

	meterShutdown, err := initMeter(ctx, res, conn)
	if err != nil {
		_ = tracerShutdown(ctx)
		_ = conn.Close()
		return nil, fmt.Errorf("telemetry.Init: init meter: %w", err)
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	shutdown := func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, defaultShutdownTimeout)
		defer cancel()

		if err := meterShutdown(shutdownCtx); err != nil {
			return fmt.Errorf("meter shutdown: %w", err)
		}
		if err := tracerShutdown(shutdownCtx); err != nil {
			return fmt.Errorf("tracer shutdown: %w", err)
		}
		return conn.Close()
	}
	return shutdown, nil
}

func newResource(cfg Config) (*resource.Resource, error) {
	version := cfg.ServiceVersion
	if version == "" {
		version = "unknown"
	}
	// NewSchemaless avoids schema URL conflict with resource.Default() when
	// go.opentelemetry.io/auto/sdk is loaded as a transitive dep with a
	// different semconv version. The merged resource inherits Default()'s URL.
	return resource.Merge(
		resource.Default(),
		resource.NewSchemaless(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(version),
		),
	)
}

func initTracer(ctx context.Context, res *resource.Resource, conn *grpc.ClientConn) (ShutdownFunc, error) {
	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithGRPCConn(conn),
		otlptracegrpc.WithTimeout(defaultExportTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}

func initMeter(ctx context.Context, res *resource.Resource, conn *grpc.ClientConn) (ShutdownFunc, error) {
	exp, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithGRPCConn(conn),
		otlpmetricgrpc.WithTimeout(defaultExportTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("create metric exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp)),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(mp)

	return mp.Shutdown, nil
}
