package repository

import (
	"context"
	"fmt"
)

// TransactionManager provides transaction handling utilities
type TransactionManager[T any] interface {
	BeginTx(ctx context.Context) (T, error)
}

// Transaction represents a generic database transaction interface
type Transaction interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// ExecuteInTransaction executes a function within a database transaction
// It handles commit/rollback automatically and supports any transaction type
func ExecuteInTransaction[T Transaction](
	ctx context.Context,
	txManager interface{ BeginTx(context.Context) (T, error) },
	fn func(tx T) error,
) error {
	tx, err := txManager.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction failed: %w, rollback failed: %v", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ExecuteInTransactionWithResult executes a function within a transaction and returns a result
func ExecuteInTransactionWithResult[T Transaction, R any](
	ctx context.Context,
	txManager interface{ BeginTx(context.Context) (T, error) },
	fn func(tx T) (R, error),
) (R, error) {
	var result R
	
	tx, err := txManager.BeginTx(ctx)
	if err != nil {
		return result, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		}
	}()

	result, err = fn(tx)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return result, fmt.Errorf("transaction failed: %w, rollback failed: %v", err, rbErr)
		}
		return result, err
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}
