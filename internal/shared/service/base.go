package service

import (
	"ride-hail/internal/shared/messaging"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

// BaseService provides common service dependencies
type BaseService struct {
	// Database connections
	DB      *pgxpool.Pool
	Queries *sqlc.Queries

	// Messaging
	Publisher      *mq.Publisher
	EventPublisher *messaging.EventPublisher
}

// NewBaseService creates a new base service with common dependencies
func NewBaseService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher) *BaseService {
	var eventPublisher *messaging.EventPublisher
	if publisher != nil {
		eventPublisher = messaging.NewEventPublisher(publisher)
	}

	return &BaseService{
		DB:             db,
		Queries:        queries,
		Publisher:      publisher,
		EventPublisher: eventPublisher,
	}
}

// ServiceOptions provides functional options for service configuration
type ServiceOptions struct {
	EnableEvents  bool
	EnableMetrics bool
	EnableTracing bool
}

// DefaultServiceOptions returns default service options
func DefaultServiceOptions() ServiceOptions {
	return ServiceOptions{
		EnableEvents:  true,
		EnableMetrics: false,
		EnableTracing: false,
	}
}

// ServiceOption is a functional option for configuring services
type ServiceOption func(*ServiceOptions)

// WithEvents enables/disables event publishing
func WithEvents(enabled bool) ServiceOption {
	return func(o *ServiceOptions) {
		o.EnableEvents = enabled
	}
}

// WithMetrics enables/disables metrics collection
func WithMetrics(enabled bool) ServiceOption {
	return func(o *ServiceOptions) {
		o.EnableMetrics = enabled
	}
}

// WithTracing enables/disables distributed tracing
func WithTracing(enabled bool) ServiceOption {
	return func(o *ServiceOptions) {
		o.EnableTracing = enabled
	}
}
