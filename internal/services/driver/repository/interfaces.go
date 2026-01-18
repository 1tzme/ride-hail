package repository

import (
	"context"
	"time"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

// DriverRepository defines business-focused operations for drivers
type DriverRepository interface {
	// Driver CRUD operations
	Create(ctx context.Context, params CreateDriverParams) (*Driver, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Driver, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status core.DriverStatus) error
	UpdateEarnings(ctx context.Context, id uuid.UUID, earnings float64) error
	GetAvailableNearby(ctx context.Context, params NearbyDriverParams) ([]Driver, error)
}

// DriverSessionRepository defines operations for driver sessions
type DriverSessionRepository interface {
	Create(ctx context.Context, driverID uuid.UUID) (*DriverSession, error)
	GetCurrent(ctx context.Context, driverID uuid.UUID) (*DriverSession, error)
	End(ctx context.Context, id uuid.UUID, totalRides int, totalEarnings float64) (*DriverSession, error)
	UpdateEarnings(ctx context.Context, id uuid.UUID, earnings float64) error
}

// DriverLocationRepository defines operations for driver locations
type DriverLocationRepository interface {
	Create(ctx context.Context, params CreateLocationParams) (*DriverLocation, error)
	GetCurrent(ctx context.Context, driverID uuid.UUID) (*DriverLocation, error)
	MoveToHistory(ctx context.Context, driverID uuid.UUID) error
}

// TransactionalDriverRepository provides transaction support for driver operations
type TransactionalDriverRepository interface {
	BeginTx(ctx context.Context) (DriverTransaction, error)
}

// DriverTransaction represents a database transaction for driver operations
type DriverTransaction interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	
	// Transaction-aware repositories
	DriverRepository() DriverRepository
	DriverSessionRepository() DriverSessionRepository
	DriverLocationRepository() DriverLocationRepository
}

// CreateDriverParams contains parameters for creating a driver
type CreateDriverParams struct {
	ID            uuid.UUID
	LicenseNumber string
	VehicleType   string
	VehicleAttrs  []byte
	Status        string
	IsVerified    bool
}

// Driver represents a driver entity
type Driver struct {
	ID            uuid.UUID
	LicenseNumber string
	VehicleType   *string
	VehicleAttrs  []byte
	Status        string
	IsVerified    bool
	TotalRides    int
	TotalEarnings float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NearbyDriverParams contains parameters for finding nearby drivers
type NearbyDriverParams struct {
	Latitude    float64
	Longitude   float64
	RadiusKm    float64
	VehicleType string
	Limit       int
}

// DriverSession represents a driver session
type DriverSession struct {
	ID            uuid.UUID
	DriverID      uuid.UUID
	StartedAt     time.Time
	EndedAt       *time.Time
	TotalRides    int
	TotalEarnings float64
}

// CreateLocationParams contains parameters for creating a location
type CreateLocationParams struct {
	DriverID  uuid.UUID
	Latitude  float64
	Longitude float64
}

// DriverLocation represents a driver's location
type DriverLocation struct {
	ID        uuid.UUID
	DriverID  uuid.UUID
	Latitude  float64
	Longitude float64
	CreatedAt time.Time
}
