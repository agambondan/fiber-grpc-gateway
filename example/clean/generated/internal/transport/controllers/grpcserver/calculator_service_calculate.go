package grpcserver

import (
	"context"

	pb "example.com/clean/calculator/pkg"
)

func (s *CalculatorServiceHandler) Calculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	return s.usecase.Calculate(ctx, req)
}
