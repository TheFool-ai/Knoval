package cache

import (
	"context"
	"errors"
	"time"
)

var (
	ErrMiss       = errors.New("cache miss")
	ErrInvalidTTL = errors.New("cache TTL must be nonnegative")
)

// Cache stores byte values. A zero TTL keeps an entry until it is deleted or evicted.
type Cache interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, string) error
	SetNX(context.Context, string, []byte, time.Duration) (bool, error)
}
