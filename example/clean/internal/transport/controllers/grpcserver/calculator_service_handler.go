package grpcserver

import (
	interfaces "example.com/clean/calculator/internal/service/interfaces"
	pb "example.com/clean/calculator/pkg"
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
