package cache

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	Name     string
}

func LoadRedisConfig() (RedisConfig, error) {
	cfg := RedisConfig{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		Name:     os.Getenv("REDIS_NAME"),
	}

	if cfg.Addr == "" {
		cfg.Addr = "localhost:6379"
	}

	if cfg.Name == "" {
		cfg.Name = "cashcraft_ledger_cache"
	}

	db := os.Getenv("REDIS_DB")
	if db == "" {
		cfg.DB = 0
	} else {
		parsedDB, err := strconv.Atoi(db)
		if err != nil || parsedDB < 0 {
			return RedisConfig{}, fmt.Errorf("invalid REDIS_DB: %q", db)
		}
		cfg.DB = parsedDB
	}

	return cfg, nil
}

func NewRedisClient(ctx context.Context, cfg RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	log.Printf(
		"Redis connected: name=%s addr=%s db=%d",
		cfg.Name,
		cfg.Addr,
		cfg.DB,
	)

	return client, nil
}
