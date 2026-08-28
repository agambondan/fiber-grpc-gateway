package inbound

import (
	"context"

	pb "example.com/hexagonal/calculator/pkg"
)

// CalculatorServiceUsecase defines inbound use cases for CalculatorService.
type CalculatorServiceUsecase interface {
	Calculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error)
}
