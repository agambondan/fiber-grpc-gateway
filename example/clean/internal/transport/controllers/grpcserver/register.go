package grpcserver

import (
	interfaces "example.com/clean/calculator/internal/service/interfaces"
	pb "example.com/clean/calculator/pkg"
	"google.golang.org/grpc"
)

// Deps groups gRPC server dependencies.
type Deps struct {
	CalculatorService interfaces.CalculatorServiceUsecase
}

// Register registers gRPC services on the server.
func Register(server *grpc.Server, deps Deps) {
	if deps.CalculatorService != nil {
		pb.RegisterCalculatorServiceServer(server, NewCalculatorServiceHandler(deps.CalculatorService))
	}
}
