package runtime

import (
	"example.com/hexagonal/calculator/internal/repository/persistence"
	usecase "example.com/hexagonal/calculator/internal/service/usecase"
	grpcserver "example.com/hexagonal/calculator/internal/transport/grpcserver"
)

// BuildStore initializes the persistence store and returns a close function.
func BuildStore(dsn string) (persistence.Store, func() error, error) {
	store, err := persistence.NewSQLiteStore(dsn)
	if err != nil {
		return nil, nil, err
	}
	return store, store.Close, nil
}

// BuildGRPCDeps wires usecase dependencies for gRPC handlers.
func BuildGRPCDeps(store persistence.Store) grpcserver.Deps {
	if store == nil {
		store = persistence.NewNoopStore()
	}
	deps := grpcserver.Deps{}
	deps.CalculatorService = usecase.NewCalculatorServiceUsecase(store)
	return deps
}
