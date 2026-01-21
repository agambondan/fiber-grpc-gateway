package grpcserver

import (
	pb "example.com/clean/calculator/pkg"
	interfaces "example.com/clean/calculator/internal/service/interfaces"
)

// CalculatorServiceHandler wires gRPC calls to usecases.
type CalculatorServiceHandler struct {
	pb.UnimplementedCalculatorServiceServer
	usecase interfaces.CalculatorServiceUsecase
}

// NewCalculatorServiceHandler builds a gRPC handler with usecase dependencies.
func NewCalculatorServiceHandler(usecase interfaces.CalculatorServiceUsecase) *CalculatorServiceHandler {
	return &CalculatorServiceHandler{usecase: usecase}
}
