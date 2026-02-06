package transaction

import (
	"context"
	"database/sql"
)

// TxManager handles database transactions
type TxManager struct {
	db *sql.DB
}

func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}

// TxKey is the context key for transaction
type contextKey string

const txKey contextKey = "tx"

// WithTransaction executes fn within a transaction
// If fn returns an error, the transaction is rolled back
// If fn succeeds, the transaction is committed
func (m *TxManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Store tx in context
	txCtx := context.WithValue(ctx, txKey, tx)

	// Execute the function
	if err := fn(txCtx); err != nil {
		// Rollback on error
		if rbErr := tx.Rollback(); rbErr != nil {
			return rbErr
		}
		return err
	}

	// Commit on success
	return tx.Commit()
}

// GetTx retrieves the transaction from context, or nil if not in transaction
func GetTx(ctx context.Context) *sql.Tx {
	tx, ok := ctx.Value(txKey).(*sql.Tx)
	if !ok {
		return nil
	}
	return tx
}

// Executor is an interface that both *sql.DB and *sql.Tx implement
type Executor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

// GetExecutor returns the transaction if available, otherwise returns the db
func GetExecutor(ctx context.Context, db *sql.DB) Executor {
	if tx := GetTx(ctx); tx != nil {
		return tx
	}
	return db
}
