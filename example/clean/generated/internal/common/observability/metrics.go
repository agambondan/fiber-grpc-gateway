package observability

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	meter             = otel.Meter("fiber-gateway")
	httpRequests      metric.Int64Counter
	httpLatencyMs     metric.Float64Histogram
	grpcClientCalls   metric.Int64Counter
	grpcClientLatency metric.Float64Histogram
	grpcServerCalls   metric.Int64Counter
	grpcServerLatency metric.Float64Histogram
)

func init() {
	var err error
	httpRequests, err = meter.Int64Counter("http.server.requests")
	if err != nil {
		return
	}
	httpLatencyMs, err = meter.Float64Histogram("http.server.latency_ms")
	if err != nil {
		return
	}
	grpcClientCalls, err = meter.Int64Counter("grpc.client.calls")
	if err != nil {
		return
	}
	grpcClientLatency, err = meter.Float64Histogram("grpc.client.latency_ms")
	if err != nil {
		return
	}
	grpcServerCalls, err = meter.Int64Counter("grpc.server.calls")
	if err != nil {
		return
	}
	grpcServerLatency, err = meter.Float64Histogram("grpc.server.latency_ms")
	if err != nil {
		return
	}
}

// HTTPMetricsMiddleware records basic HTTP metrics for Fiber handlers.
func HTTPMetricsMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("http.method", c.Method()),
			attribute.String("http.route", c.Path()),
			attribute.Int("http.status_code", c.Response().StatusCode()),
		}
		httpRequests.Add(c.Context(), 1, metric.WithAttributes(attrs...))
		httpLatencyMs.Record(c.Context(), latency, metric.WithAttributes(attrs...))
		return err
	}
}

// UnaryClientMetricsInterceptor records gRPC client metrics.
func UnaryClientMetricsInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		code := status.Code(err).String()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("grpc.method", method),
			attribute.String("grpc.code", code),
		}
		grpcClientCalls.Add(ctx, 1, metric.WithAttributes(attrs...))
		grpcClientLatency.Record(ctx, latency, metric.WithAttributes(attrs...))
		return err
	}
}

// UnaryServerMetricsInterceptor records gRPC server metrics.
func UnaryServerMetricsInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err).String()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("grpc.method", info.FullMethod),
			attribute.String("grpc.code", code),
		}
		grpcServerCalls.Add(ctx, 1, metric.WithAttributes(attrs...))
		grpcServerLatency.Record(ctx, latency, metric.WithAttributes(attrs...))
		return resp, err
	}
}
