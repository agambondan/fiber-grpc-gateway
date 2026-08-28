package grpcserver

import (
	inbound "example.com/hexagonal/calculator/internal/service/ports/inbound"
	pb "example.com/hexagonal/calculator/pkg"
)

// CalculatorServiceHandler wires gRPC calls to usecases.
type CalculatorServiceHandler struct {
	pb.UnimplementedCalculatorServiceServer
	usecase inbound.CalculatorServiceUsecase
}

// NewCalculatorServiceHandler builds a gRPC handler with usecase dependencies.
func NewCalculatorServiceHandler(usecase inbound.CalculatorServiceUsecase) *CalculatorServiceHandler {
	return &CalculatorServiceHandler{usecase: usecase}
}
