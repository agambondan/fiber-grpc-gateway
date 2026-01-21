package usecase

import (
	"example.com/hexagonal/calculator/internal/repository/persistence"
	"example.com/hexagonal/calculator/internal/service/ports/inbound"
)

// CalculatorServiceUsecase implements CalculatorServiceUsecase.
type CalculatorServiceUsecase struct {
	store persistence.Store
}

// NewCalculatorServiceUsecase creates a new CalculatorServiceUsecase.
func NewCalculatorServiceUsecase(store persistence.Store) *CalculatorServiceUsecase {
	if store == nil {
		store = persistence.NewNoopStore()
	}
	return &CalculatorServiceUsecase{store: store}
}

var _ inbound.CalculatorServiceUsecase = (*CalculatorServiceUsecase)(nil)
