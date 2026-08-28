package observability

import (
	"context"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/zap"
)

// Init initializes a tracer and meter provider. Returns a shutdown function.
func Init(enabled bool) func() {
	if !enabled {
		return func() {}
	}

	res := resource.Empty()
	tp := trace.NewTracerProvider(trace.WithResource(res))
	mp := metric.NewMeterProvider(metric.WithResource(res))

	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint != "" {
		ctx := context.Background()
		insecure := parseBoolEnv("OTEL_EXPORTER_OTLP_INSECURE", true)
		traceOpts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(endpoint)}
		metricOpts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpoint(endpoint)}
		if insecure {
			traceOpts = append(traceOpts, otlptracegrpc.WithInsecure())
			metricOpts = append(metricOpts, otlpmetricgrpc.WithInsecure())
		}

		traceExp, err := otlptracegrpc.New(ctx, traceOpts...)
		if err != nil {
			zap.L().Error("otel trace exporter error", zap.Error(err))
		} else {
			tp = trace.NewTracerProvider(
				trace.WithResource(res),
				trace.WithBatcher(traceExp),
			)
		}

		metricExp, err := otlpmetricgrpc.New(ctx, metricOpts...)
		if err != nil {
			zap.L().Error("otel metric exporter error", zap.Error(err))
		} else {
			mp = metric.NewMeterProvider(
				metric.WithResource(res),
				metric.WithReader(metric.NewPeriodicReader(metricExp)),
			)
		}
	}

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)

	return func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			zap.L().Error("otel shutdown error", zap.Error(err))
		}
		if err := mp.Shutdown(context.Background()); err != nil {
			zap.L().Error("otel metrics shutdown error", zap.Error(err))
		}
	}
}

func parseBoolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "y"
}
