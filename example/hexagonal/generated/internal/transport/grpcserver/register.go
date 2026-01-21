package grpcserver
import (
	pb "example.com/hexagonal/calculator/pkg"
	inbound "example.com/hexagonal/calculator/internal/service/ports/inbound"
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
