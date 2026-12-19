package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ledger/internal/service"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	if client == nil {
		return nil
	}

	return &RedisCache{client: client}
}

func (c *RedisCache) Get(
	ctx context.Context,
	key string,
) ([]byte, error) {
	data, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, service.ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (c *RedisCache) Set(
	ctx context.Context,
	key string,
	value []byte,
	ttl time.Duration,
) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *RedisCache) Delete(
	ctx context.Context,
	key string,
) error {
	return c.client.Del(ctx, key).Err()
}

func (r *RedisCache) DeleteByPrefix(
	ctx context.Context,
	prefix string,
) error {
	var cursor uint64

	for {
		keys, nextCursor, err := r.client.Scan(
			ctx,
			cursor,
			prefix+"*",
			100,
		).Result()
		if err != nil {
			return fmt.Errorf("failed to scan cache keys: %w", err)
		}

		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("failed to delete cache keys: %w", err)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}

var _ service.Cache = (*RedisCache)(nil)
