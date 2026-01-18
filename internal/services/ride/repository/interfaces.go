package repository

import (
	"context"
	"time"

	"ride-hail/pkg/uuid"
)

// RideRepository defines business-focused operations for rides
type RideRepository interface {
	// Ride CRUD operations
	Create(ctx context.Context, params CreateRideParams) (*Ride, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Ride, error)
	Cancel(ctx context.Context, id uuid.UUID, reason string) (*Ride, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateDriver(ctx context.Context, id uuid.UUID, driverID uuid.UUID, status string) error
	UpdateStarted(ctx context.Context, id uuid.UUID) error
	Complete(ctx context.Context, id uuid.UUID, finalFare float64) error
	CancelTimedOut(ctx context.Context) error
	
	// Counter operations
	IncrementRideCounter(ctx context.Context, date time.Time) (int64, error)
}

// CoordinateRepository defines operations for managing coordinates
type CoordinateRepository interface {
	Create(ctx context.Context, params CreateCoordinateParams) (*Coordinate, error)
}

// RideEventRepository defines operations for ride event tracking
type RideEventRepository interface {
	Create(ctx context.Context, params CreateRideEventParams) error
}

// CreateRideParams contains parameters for creating a ride
type CreateRideParams struct {
	RideNumber               string
	PassengerID              uuid.UUID
	VehicleType              string
	EstimatedFare            float64
	PickupCoordinateID       uuid.UUID
	DestinationCoordinateID  uuid.UUID
	EstimatedDistanceKm      float64
	EstimatedDurationMinutes int
}

// Ride represents a ride entity
type Ride struct {
	ID                       uuid.UUID
	RideNumber               string
	PassengerID              uuid.UUID
	DriverID                 *uuid.UUID
	Status                   *string
	VehicleType              *string
	EstimatedFare            float64
	ActualFare               *float64
	PickupCoordinateID       uuid.UUID
	DestinationCoordinateID  uuid.UUID
	EstimatedDistanceKm      float64
	EstimatedDurationMinutes *int
	RequestedAt              time.Time
	AcceptedAt               *time.Time
	StartedAt                *time.Time
	CompletedAt              *time.Time
	CancelledAt              *time.Time
	CancellationReason       *string
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// CreateCoordinateParams contains parameters for creating a coordinate
type CreateCoordinateParams struct {
	EntityID   uuid.UUID
	EntityType string
	Address    string
	Latitude   float64
	Longitude  float64
}

// Coordinate represents a location coordinate
type Coordinate struct {
	ID        uuid.UUID
	EntityID  uuid.UUID
	Address   string
	Latitude  float64
	Longitude float64
	CreatedAt time.Time
}

// CreateRideEventParams contains parameters for creating a ride event
type CreateRideEventParams struct {
	RideID    uuid.UUID
	EventType string
	EventData []byte
}

// TransactionalRepository provides transaction support
type TransactionalRepository interface {
	BeginTx(ctx context.Context) (Transaction, error)
}

// Transaction represents a database transaction
type Transaction interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	
	// Transaction-aware repositories
	RideRepository() RideRepository
	CoordinateRepository() CoordinateRepository
	RideEventRepository() RideEventRepository
}
