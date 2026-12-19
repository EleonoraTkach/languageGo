package app

import (
	"context"
	"fmt"

	"ledger/db"
	"ledger/internal/cache"
	"ledger/internal/repository/postgres"
	"ledger/internal/service"
)

func NewLedger(ctx context.Context) (service.Service, func(), error) {
	database, err := db.NewDB(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"failed to initialize database: %w", err,
		)
	}

	redisConfig, err := cache.LoadRedisConfig()
	if err != nil {
		_ = database.Close()
		return nil, nil, fmt.Errorf(
			"failed to load Redis config: %w", err,
		)
	}

	redisClient, err := cache.NewRedisClient(ctx, redisConfig)
	if err != nil {
		fmt.Printf(
			"WARNING: Redis unavailable, caching disabled: %v\n",
			err,
		)
		redisClient = nil
	}

	storage := postgres.NewStorage(database)

	var redisCache service.Cache

	if redisClient != nil {
		redisCache = cache.NewRedisCache(redisClient)
	}

	ledgerService := service.NewLedgerService(storage, storage, redisCache)

	closeFn := func() {
		if redisClient != nil {
			_ = redisClient.Close()
		}
		_ = database.Close()
	}

	return ledgerService, closeFn, nil
}
