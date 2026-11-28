package db

import "context"

// TxManager abstracts a single local PostgreSQL transaction for atomic ChangeSets.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
