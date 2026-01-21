package observability

import (
	"google.golang.org/grpc/stats"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
)

// ClientStatsHandler returns an OpenTelemetry stats handler for gRPC clients.
func ClientStatsHandler() stats.Handler {
	return otelgrpc.NewClientHandler()
}

// ServerStatsHandler returns an OpenTelemetry stats handler for gRPC servers.
func ServerStatsHandler() stats.Handler {
	return otelgrpc.NewServerHandler()
}
