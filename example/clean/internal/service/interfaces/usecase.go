package interfaces

import (
	"context"

	pb "example.com/clean/calculator/pkg"
)

// CalculatorServiceUsecase defines use cases for CalculatorService.
type CalculatorServiceUsecase interface {
	Calculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error)
}
