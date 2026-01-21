package usecase

import (
	"context"
	"testing"

	"example.com/hexagonal/calculator/internal/repository/persistence"
	pb "example.com/hexagonal/calculator/pkg"
)

func TestCalculatorServiceUsecase_Calculate(t *testing.T) {
	store := persistence.NewMemoryStore()
	usecase := NewCalculatorServiceUsecase(store)

	req := &pb.CalculateRequest{}
	resp, err := usecase.Calculate(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil {
		t.Fatal("expected response")
	}

	calls := store.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	if calls[0].Service != "CalculatorService" || calls[0].Method != "Calculate" {
		t.Fatalf("unexpected call: %s/%s", calls[0].Service, calls[0].Method)
	}
	if calls[0].Request != req {
		t.Fatalf("expected request to be recorded")
	}
}
