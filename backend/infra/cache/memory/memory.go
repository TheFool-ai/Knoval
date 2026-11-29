package memory

import (
	"bytes"
	"context"
	"sync"
	"time"

	"knova/backend/infra/cache"
)

type entry struct {
	value   []byte
	expires time.Time
}

type Cache struct {
	mu        sync.Mutex
	entries   map[string]entry
	now       func() time.Time
	nextSweep time.Time
}

var _ cache.Cache = (*Cache)(nil)

func New() *Cache {
	return &Cache{entries: make(map[string]entry), now: time.Now}
}

func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	item, ok := c.live(key, c.now())
	if !ok {
		return nil, cache.ErrMiss
	}
	return bytes.Clone(item.value), nil
}

func (c *Cache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	_, err := c.store(ctx, key, value, ttl, false)
	return err
}

func (c *Cache) SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error) {
	return c.store(ctx, key, value, ttl, true)
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	delete(c.entries, key)
	return nil
}

func (c *Cache) store(ctx context.Context, key string, value []byte, ttl time.Duration, onlyAbsent bool) (bool, error) {
	if ttl < 0 {
		return false, cache.ErrInvalidTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	now := c.now()
	if !now.Before(c.nextSweep) {
		for key := range c.entries {
			c.live(key, now)
		}
		c.nextSweep = now.Add(time.Minute)
	}
	if _, exists := c.live(key, now); onlyAbsent && exists {
		return false, nil
	}
	item := entry{value: bytes.Clone(value)}
	if ttl > 0 {
		item.expires = now.Add(ttl)
	}
	c.entries[key] = item
	return true, nil
}

func (c *Cache) live(key string, now time.Time) (entry, bool) {
	item, ok := c.entries[key]
	if ok && !item.expires.IsZero() && !now.Before(item.expires) {
		delete(c.entries, key)
		return entry{}, false
	}
	return item, ok
}
