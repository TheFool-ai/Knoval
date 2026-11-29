package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolConfig struct {
	DSN             string
	MinConns        int32
	MaxConns        int32
	MaxConnLifetime time.Duration
}

func NewPool(ctx context.Context, settings PoolConfig) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(settings.DSN)
	if err != nil {
		// Parse errors may contain the connection string.
		return nil, errors.New("parse PostgreSQL connection settings")
	}
	config.MinConns = settings.MinConns
	config.MaxConns = settings.MaxConns
	config.MaxConnLifetime = settings.MaxConnLifetime
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return pool, nil
}
