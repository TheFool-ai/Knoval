package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"knova/backend/infra/cache"
)

func TestCache(t *testing.T) {
	ctx := context.Background()
	c := New()
	now := time.Now()
	c.now = func() time.Time { return now }
	if _, err := c.Get(ctx, "key"); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("missing key: %v", err)
	}
	value := []byte("one")
	if ok, err := c.SetNX(ctx, "key", value, time.Second); err != nil || !ok {
		t.Fatalf("first SetNX: %v, %v", ok, err)
	}
	value[0] = 'X'
	if ok, err := c.SetNX(ctx, "key", []byte("two"), 0); err != nil || ok {
		t.Fatalf("existing SetNX: %v, %v", ok, err)
	}
	got, err := c.Get(ctx, "key")
	if err != nil || string(got) != "one" {
		t.Fatalf("Get: %q, %v", got, err)
	}
	got[0] = 'X'
	if got, err := c.Get(ctx, "key"); err != nil || string(got) != "one" {
		t.Fatalf("Get leaked storage: %q, %v", got, err)
	}
	now = now.Add(time.Second)
	if _, err := c.Get(ctx, "key"); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("expired key: %v", err)
	}
	if err := c.Set(ctx, "key", []byte("two"), 0); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, "key"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "key"); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("deleted key: %v", err)
	}
}
