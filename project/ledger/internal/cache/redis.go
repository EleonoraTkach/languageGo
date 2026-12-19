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

	DialTimeout   time.Duration
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	PoolTimeout   time.Duration
	MaxRetries    int
	DialerRetries int
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("invalid %s: %q", key, value)
	}

	return duration, nil
}

func getIntEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %q", key, value)
	}

	return n, nil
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

	db, err := getIntEnv("REDIS_DB", 0)
	if err != nil || db < 0 {
		return RedisConfig{}, fmt.Errorf("invalid REDIS_DB")
	}
	cfg.DB = db

	if cfg.DialTimeout, err = getDurationEnv("REDIS_DIAL_TIMEOUT", 2*time.Second); err != nil {
		return RedisConfig{}, err
	}

	if cfg.ReadTimeout, err = getDurationEnv("REDIS_READ_TIMEOUT", time.Second); err != nil {
		return RedisConfig{}, err
	}

	if cfg.WriteTimeout, err = getDurationEnv("REDIS_WRITE_TIMEOUT", time.Second); err != nil {
		return RedisConfig{}, err
	}

	if cfg.PoolTimeout, err = getDurationEnv("REDIS_POOL_TIMEOUT", 2*time.Second); err != nil {
		return RedisConfig{}, err
	}

	if cfg.MaxRetries, err = getIntEnv("REDIS_MAX_RETRIES", -1); err != nil || cfg.MaxRetries < -1 {
		return RedisConfig{}, fmt.Errorf("invalid REDIS_MAX_RETRIES")
	}

	if cfg.DialerRetries, err = getIntEnv("REDIS_DIALER_RETRIES", 1); err != nil || cfg.DialerRetries < 0 {
		return RedisConfig{}, fmt.Errorf("invalid REDIS_DIALER_RETRIES")
	}

	return cfg, nil
}

func NewRedisClient(ctx context.Context, cfg RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,

		DialTimeout:   cfg.DialTimeout,
		ReadTimeout:   cfg.ReadTimeout,
		WriteTimeout:  cfg.WriteTimeout,
		PoolTimeout:   cfg.PoolTimeout,
		MaxRetries:    cfg.MaxRetries,
		DialerRetries: cfg.DialerRetries,

		ContextTimeoutEnabled: true,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	log.Printf(
		"Redis connected: name=%s addr=%s db=%d",
		cfg.Name, cfg.Addr, cfg.DB,
	)

	return client, nil
}
