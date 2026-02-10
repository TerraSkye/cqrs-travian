package main

import (
	"context"
	"errors"
	"os"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.38.0"
)

var BuildNumber = "local"

// setupOTelSDK bootstraps the OpenTelemetry pipeline.
// If it does not return an error, make sure to call shutdown for proper cleanup.
func setupOTelSDK(ctx context.Context) (func(context.Context) error, error) {
	var shutdownFuncs []func(context.Context) error
	var err error

	resources, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(os.Getenv("APP_NAME")),
			semconv.ServiceVersionKey.String(BuildNumber),
		),
		resource.WithTelemetrySDK(),
	)

	if err != nil {
		return nil, err
	}

	// shutdown calls cleanup functions registered via shutdownFuncs.
	// The errors from the calls are joined.
	// Each registered cleanup will be invoked once.
	shutdown := func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	// handleErr calls shutdown for cleanup and makes sure that all errors are returned.
	handleErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// Set up propagator.
	prop := newPropagator()
	otel.SetTextMapPropagator(prop)

	// Set up trace provider.
	tracerProvider, err := newTracerProvider(resources)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)

	otel.SetTracerProvider(tracerProvider)

	// Set up meter provider.
	meterProvider, err := newMeterProvider(resources)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, meterProvider.Shutdown)

	otel.SetMeterProvider(meterProvider)

	return shutdown, err
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTracerProvider(resources *resource.Resource) (*trace.TracerProvider, error) {

	traceExporter, err := otlptracegrpc.New(context.Background(),
		otlptracegrpc.WithEndpoint(os.Getenv("OTEL_ADDR")),
		otlptracegrpc.WithInsecure(),
	)

	bsp := trace.NewBatchSpanProcessor(traceExporter)

	if err != nil {
		return nil, err
	}

	var sampler trace.Sampler

	if rate, err := strconv.Atoi(os.Getenv("OTEL_SAMPLE_RATE")); err != nil {
		sampler = trace.TraceIDRatioBased(0.1)
	} else if rate > 0 {
		sampler = trace.TraceIDRatioBased(float64(rate) / 100)
	} else {
		sampler = trace.NeverSample()
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithSpanProcessor(bsp),
		trace.WithSampler(trace.ParentBased(sampler)),
		trace.WithBatcher(traceExporter),
		trace.WithResource(resources),
	)

	return tracerProvider, nil
}

func newMeterProvider(resources *resource.Resource) (*metric.MeterProvider, error) {

	metricExporter, err := otlpmetricgrpc.New(context.Background(),
		otlpmetricgrpc.WithEndpoint(os.Getenv("OTEL_ADDR")),
		otlpmetricgrpc.WithInsecure(),
	)

	if err != nil {
		return nil, err
	}

	//metricExporter, err := stdoutmetric.New()
	//if err != nil {
	//	return nil, err
	//}
	meterProvider := metric.NewMeterProvider(
		metric.WithReader(
			metric.NewPeriodicReader(metricExporter)),
		metric.WithResource(resources),
	)
	return meterProvider, nil
}
