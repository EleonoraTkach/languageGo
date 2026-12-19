package cache

import (
	"context"
	s "ledger/internal/service"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func setupRedisCache(t *testing.T) (*RedisCache, context.Context) {
	t.Helper()

	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   15,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Skipf("Redis недоступен: %v", err)
	}

	t.Cleanup(func() {
		_ = client.FlushDB(ctx).Err()
		_ = client.Close()
	})

	return NewRedisCache(client), ctx
}

func TestRedisCache_SetAndGet(t *testing.T) {
	c, ctx := setupRedisCache(t)

	key := "test:cache:set-get"
	value := []byte(`{"name":"test"}`)

	err := c.Set(ctx, key, value, time.Minute)
	require.NoError(t, err)

	got, err := c.Get(ctx, key)
	require.NoError(t, err)
	require.Equal(t, value, got)
}

func TestRedisCache_GetMissingKey(t *testing.T) {
	c, ctx := setupRedisCache(t)

	_, err := c.Get(ctx, "test:cache:missing")

	require.ErrorIs(t, err, s.ErrCacheMiss)
}

func TestRedisCache_Delete(t *testing.T) {
	c, ctx := setupRedisCache(t)

	key := "test:cache:delete"

	require.NoError(t, c.Set(ctx, key, []byte("value"), time.Minute))
	require.NoError(t, c.Delete(ctx, key))

	_, err := c.Get(ctx, key)
	require.ErrorIs(t, err, s.ErrCacheMiss)
}

func TestRedisCache_DeleteByPrefix(t *testing.T) {
	c, ctx := setupRedisCache(t)

	require.NoError(t, c.Set(ctx, "report:summary:1:2026-01-01", []byte("first"), time.Minute))
	require.NoError(t, c.Set(ctx, "report:summary:1:2026-02-01", []byte("second"), time.Minute))
	require.NoError(t, c.Set(ctx, "report:summary:2:2026-01-01", []byte("other-user"), time.Minute))

	require.NoError(t, c.DeleteByPrefix(ctx, "report:summary:1:"))

	_, err := c.Get(ctx, "report:summary:1:2026-01-01")
	require.ErrorIs(t, err, s.ErrCacheMiss)

	_, err = c.Get(ctx, "report:summary:1:2026-02-01")
	require.ErrorIs(t, err, s.ErrCacheMiss)

	got, err := c.Get(ctx, "report:summary:2:2026-01-01")
	require.NoError(t, err)
	require.Equal(t, []byte("other-user"), got)
}

func TestRedisCache_SetExpiration(t *testing.T) {
	c, ctx := setupRedisCache(t)

	key := "test:cache:expiration"

	require.NoError(t, c.Set(ctx, key, []byte("value"), 100*time.Millisecond))

	time.Sleep(200 * time.Millisecond)

	_, err := c.Get(ctx, key)
	require.ErrorIs(t, err, s.ErrCacheMiss)
}
