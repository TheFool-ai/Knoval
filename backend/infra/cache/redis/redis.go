package redis

import (
	"context"
	"errors"
	"time"

	client "github.com/redis/go-redis/v9"

	"knova/backend/infra/cache"
)

type Cache struct {
	client *client.Client
}

var _ cache.Cache = (*Cache)(nil)

func New(addr, password string, db int) *Cache {
	return &Cache{client: client.NewClient(&client.Options{
		Addr: addr, Password: password, DB: db, ContextTimeoutEnabled: true,
	})}
}

func (c *Cache) Ping(ctx context.Context) error { return c.client.Ping(ctx).Err() }
func (c *Cache) Close() error { return c.client.Close() }

func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, client.Nil) {
		return nil, cache.ErrMiss
	}
	return value, err
}

func (c *Cache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl < 0 {
		return cache.ErrInvalidTTL
	}
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		return false, cache.ErrInvalidTTL
	}
	return c.client.SetNX(ctx, key, value, ttl).Result()
}
