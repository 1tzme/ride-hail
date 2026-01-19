package repository

import (
	"context"
)

// BaseTransactionalRepository defines a common interface for transactional repositories
// This interface can be embedded in service-specific transaction interfaces
type BaseTransactionalRepository[T Transaction] interface {
	BeginTx(ctx context.Context) (T, error)
}

// BaseRepository provides common patterns for repositories
type BaseRepository struct {
	// Can be extended with common methods like logging, metrics, etc.
}

// RepositoryError represents a repository-level error
type RepositoryError struct {
	Op      string // Operation that failed
	Entity  string // Entity type (e.g., "ride", "driver")
	Err     error  // Underlying error
	Context string // Additional context
}

func (e *RepositoryError) Error() string {
	if e.Context != "" {
		return e.Op + " " + e.Entity + ": " + e.Context + ": " + e.Err.Error()
	}
	return e.Op + " " + e.Entity + ": " + e.Err.Error()
}

func (e *RepositoryError) Unwrap() error {
	return e.Err
}

// NewRepositoryError creates a new repository error
func NewRepositoryError(op, entity string, err error) *RepositoryError {
	return &RepositoryError{
		Op:     op,
		Entity: entity,
		Err:    err,
	}
}

// NewRepositoryErrorWithContext creates a new repository error with context
func NewRepositoryErrorWithContext(op, entity, context string, err error) *RepositoryError {
	return &RepositoryError{
		Op:      op,
		Entity:  entity,
		Context: context,
		Err:     err,
	}
}
