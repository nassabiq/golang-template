package tracing

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

// InitTracerProvider initializes the OpenTelemetry tracer provider.
func InitTracerProvider(ctx context.Context, serviceName, collectorEndpoint string) (func(context.Context) error, error) {
	// Configure the OTLP exporter to send traces to the collector
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithInsecure(), // For local development usually insecure
		otlptracegrpc.WithEndpoint(collectorEndpoint),
	)
	if err != nil {
		return nil, err
	}

	// Define resources (service name, version, etc.)
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
	if err != nil {
		return nil, err
	}

	// Create the Tracer Provider offering traces to the exporter
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Set the global Tracer Provider
	otel.SetTracerProvider(tp)

	// Set the global TextMapPropagator to propagation.TraceContext{}
	// This ensures trace context is propagated across services (e.g. gRPC metadata)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Return a shutdown function
	return tp.Shutdown, nil
}
