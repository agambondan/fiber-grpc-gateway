package grpcserver

import (
	inbound "example.com/hexagonal/calculator/internal/service/ports/inbound"
	pb "example.com/hexagonal/calculator/pkg"
	"google.golang.org/grpc"
)

// Deps groups gRPC server dependencies.
type Deps struct {
	CalculatorService inbound.CalculatorServiceUsecase
}

// Register registers gRPC services on the server.
func Register(server *grpc.Server, deps Deps) {
	if deps.CalculatorService != nil {
		pb.RegisterCalculatorServiceServer(server, NewCalculatorServiceHandler(deps.CalculatorService))
	}
}
