package grpcserver

import (
	"context"

	apperrors "example.com/hexagonal/calculator/internal/common/errors"
	pb "example.com/hexagonal/calculator/pkg"
)

func (s *CalculatorServiceHandler) Calculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ToStatus(err)
	}
	resp, err := s.usecase.Calculate(ctx, req)
	if err != nil {
		return nil, apperrors.ToStatus(err)
	}
	return resp, nil
}
