package grpcclient

import (
	"context"
	"time"

	"example.com/hexagonal/calculator/internal/common/logger"
	"example.com/hexagonal/calculator/internal/common/observability"
	pb "example.com/hexagonal/calculator/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

// Options configures gRPC client behavior.
type Options struct {
	Timeout       time.Duration
	RetryAttempts int
	RetryBackoff  time.Duration
}

// Client wraps gRPC clients for the gateway.
type Client struct {
	addr string
	conn *grpc.ClientConn
	opts Options
}

// New creates a new gRPC client wrapper.
func New(addr string, opts Options) (*Client, error) {
	opts = normalizeOptions(opts)

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(observability.ClientStatsHandler()),
		grpc.WithChainUnaryInterceptor(
			clientUnaryTimeout(opts.Timeout),
			clientUnaryLogger(),
			observability.UnaryClientMetricsInterceptor(),
		),
	)
	if err != nil {
		return nil, err
	}
	return &Client{addr: addr, conn: conn, opts: opts}, nil
}

// Addr returns the configured gRPC address.
func (c *Client) Addr() string {
	return c.addr
}

// Close releases the gRPC connection.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// HealthCheck checks gRPC health status.
func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (struct{}, error) {
		client := grpc_health_v1.NewHealthClient(c.conn)
		_, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		return struct{}{}, err
	})
	return err
}


// CalculatorService/Calculate calls the gRPC method.
func (c *Client) CalculatorServiceCalculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.CalculateResponse, error) {
		client := pb.NewCalculatorServiceClient(c.conn)
		return client.Calculate(ctx, req)
	})
}


func withRetry[T any](ctx context.Context, attempts int, backoff time.Duration, fn func(context.Context) (T, error)) (T, error) {
	var lastErr error
	var zero T
	for i := 0; i < attempts; i++ {
		response, err := fn(ctx)
		if err == nil {
			return response, nil
		}
		lastErr = err
		time.Sleep(backoff)
		backoff = backoff * 2
	}
	return zero, lastErr
}

func normalizeOptions(opts Options) Options {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	if opts.RetryAttempts <= 0 {
		opts.RetryAttempts = 2
	}
	if opts.RetryBackoff <= 0 {
		opts.RetryBackoff = 200 * time.Millisecond
	}
	return opts
}

func clientUnaryTimeout(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if timeout <= 0 {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		if _, ok := ctx.Deadline(); ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func clientUnaryLogger() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		requestID := ""
		if md, ok := metadata.FromOutgoingContext(ctx); ok {
			if values := md.Get("x-request-id"); len(values) > 0 {
				requestID = values[0]
			}
		}
		logger.FromContext(ctx).Info("grpc client request",
			zap.String("grpc.method", method),
			zap.Int64("grpc.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return err
	}
}
