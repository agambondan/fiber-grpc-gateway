package usecase

import (
	"context"
	"errors"
	"testing"

	mocks "example.com/hexagonal/calculator/internal/repository/persistence/mocks"
	pb "example.com/hexagonal/calculator/pkg"
	"github.com/stretchr/testify/mock"
)

func TestCalculatorServiceUsecase_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		saveErr error
		wantErr bool
	}{
		{name: "ok"},
		{name: "store error", saveErr: errors.New("store error"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := mocks.NewStore(t)
			usecase := NewCalculatorServiceUsecase(store)
			req := &pb.CalculateRequest{}

			store.On("SaveCall", mock.Anything, "CalculatorService", "Calculate", req, mock.Anything).
				Return(tt.saveErr).
				Once()

			resp, err := usecase.Calculate(context.Background(), req)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response")
			}
		})
	}
}
