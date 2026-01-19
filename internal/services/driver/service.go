package driver

import (
	"context"
	"encoding/json"
	"fmt"

	"ride-hail/internal/services/driver/repository"
	"ride-hail/internal/services/driver/specification"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

const driverEarningsRate = 0.8

// DriverService handles core driver business logic and orchestration
type DriverService struct {
	// Legacy - to be removed
	db      *pgxpool.Pool
	queries *sqlc.Queries

	// New repository-based architecture
	txRepo       repository.TransactionalDriverRepository
	driverRepo   repository.DriverRepository
	sessionRepo  repository.DriverSessionRepository
	locationRepo repository.DriverLocationRepository

	publisher *mq.Publisher
	spec      *specification.DriverSpecification
}

// NewDriverService creates a new driver service instance
func NewDriverService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher) *DriverService {
	return &DriverService{
		db:           db,
		queries:      queries,
		txRepo:       repository.NewTransactionalDriverRepository(db),
		driverRepo:   repository.NewDriverRepository(queries),
		sessionRepo:  repository.NewDriverSessionRepository(queries),
		locationRepo: repository.NewDriverLocationRepository(queries),
		publisher:    publisher,
		spec:         specification.NewDriverSpecification(queries),
	}
}

// RegisterDriver registers a new driver with license and vehicle information
func (s *DriverService) RegisterDriver(ctx context.Context, userID uuid.UUID, licenseNumber string, vehicleType string, vehicleAttrs map[string]interface{}) error {
	vehicleAttrsJSON, err := json.Marshal(vehicleAttrs)
	if err != nil {
		return fmt.Errorf("failed to marshal vehicle_attrs: %w", err)
	}

	_, err = s.driverRepo.Create(ctx, repository.CreateDriverParams{
		ID:            userID,
		LicenseNumber: licenseNumber,
		VehicleType:   vehicleType,
		VehicleAttrs:  vehicleAttrsJSON,
		Status:        core.DriverStatusOffline.String(),
		IsVerified:    false,
	})
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	return nil
}
