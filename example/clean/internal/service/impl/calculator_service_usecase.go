package impl

import (
	"example.com/clean/calculator/internal/repository/persistence"
	"example.com/clean/calculator/internal/service/interfaces"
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

var _ interfaces.CalculatorServiceUsecase = (*CalculatorServiceUsecase)(nil)
