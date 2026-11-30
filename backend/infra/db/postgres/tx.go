package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type TxManager struct{ pool *pgxpool.Pool }

type txKey struct{ pool *pgxpool.Pool }

type transaction struct {
	tx          pgx.Tx
	afterCommit []func()
}

func (m *TxManager) InTransaction(ctx context.Context) bool {
	return m.transaction(ctx) != nil
}

// AfterCommit runs fn immediately outside a transaction, or after the enclosing
// transaction commits. Callers must use the transaction context synchronously.
func (m *TxManager) AfterCommit(ctx context.Context, fn func()) {
	if state := m.transaction(ctx); state != nil {
		state.afterCommit = append(state.afterCommit, fn)
		return
	}
	fn()
}

func (m *TxManager) transaction(ctx context.Context) *transaction {
	state, _ := ctx.Value(txKey{m.pool}).(*transaction)
	return state
}

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

// DB returns the current transaction for this pool, or the pool itself.
func (m *TxManager) DB(ctx context.Context) DBTX {
	if state := m.transaction(ctx); state != nil {
		return state.tx
	}
	return m.pool
}

func FromContext(ctx context.Context, pool *pgxpool.Pool) DBTX {
	return (&TxManager{pool: pool}).DB(ctx)
}

// WithinTx runs fn in a transaction, using a savepoint when the pool already has a transaction in ctx.
func (m *TxManager) WithinTx(ctx context.Context, fn func(context.Context) error) (err error) {
	var beginner interface{ Begin(context.Context) (pgx.Tx, error) } = m.pool
	key := txKey{m.pool}
	parent := m.transaction(ctx)
	if parent != nil {
		beginner = parent.tx
	}
	tx, err := beginner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if rollbackErr := tx.Rollback(cleanup); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("rollback transaction: %w", rollbackErr))
		}
	}()
	state := &transaction{tx: tx}
	if err := fn(context.WithValue(ctx, key, state)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	if parent != nil {
		parent.afterCommit = append(parent.afterCommit, state.afterCommit...)
	} else {
		for _, callback := range state.afterCommit {
			callback()
		}
	}
	return nil
}
