package runtime

import (
	"example.com/clean/calculator/internal/repository/persistence"
	impl "example.com/clean/calculator/internal/service/impl"
	grpcserver "example.com/clean/calculator/internal/transport/controllers/grpcserver"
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
	deps.CalculatorService = impl.NewCalculatorServiceUsecase(store)
	return deps
}
