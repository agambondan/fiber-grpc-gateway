package grpcserver

import (
	pb "example.com/hexagonal/calculator/pkg"
	inbound "example.com/hexagonal/calculator/internal/service/ports/inbound"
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
