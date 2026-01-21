package usecase

import (
	"context"

	pb "example.com/hexagonal/calculator/pkg"
)

func (u *CalculatorServiceUsecase) Calculate(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	_ = req
	// TODO: implement business logic.
	resp := &pb.CalculateResponse{}
	if err := u.store.SaveCall(ctx, "CalculatorService", "Calculate", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
