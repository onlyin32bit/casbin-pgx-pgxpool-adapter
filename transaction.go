package pgxadapter

import (
	"context"
	"fmt"

	"github.com/casbin/casbin/v3/persist"
	"github.com/jackc/pgx/v5"
)

// NewAdapterByTx creates a new adapter with the given pgx.Tx.
// This is used for transaction support.
func NewAdapterByTx(tx pgx.Tx, opts ...Option) *Adapter {
	a := &Adapter{
		pool:      tx,
		tableName: "casbin_rule",
	}
	a.applyOptions(opts...)
	return a
}

// BeginTransaction starts a new transaction and returns a new adapter generic to that transaction.
func (a *Adapter) BeginTransaction(ctx context.Context) (persist.TransactionContext, error) {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	// Inherit table name
	return NewAdapterByTx(tx, WithTableName(a.tableName)), nil
}

// Commit commits the transaction.
func (a *Adapter) Commit() error {
	if tx, ok := a.pool.(pgx.Tx); ok {
		return tx.Commit(context.Background())
	}
	return fmt.Errorf("adapter is not in a transaction")
}

// Rollback rolls back the transaction.
func (a *Adapter) Rollback() error {
	if tx, ok := a.pool.(pgx.Tx); ok {
		return tx.Rollback(context.Background())
	}
	return fmt.Errorf("adapter is not in a transaction")
}

// GetAdapter returns the adapter.
// This is used for TransactionContext.
func (a *Adapter) GetAdapter() persist.Adapter {
	return a
}
