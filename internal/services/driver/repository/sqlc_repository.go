package repository

import (
	"context"
	"fmt"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sqlcDriverRepository implements DriverRepository using sqlc
type sqlcDriverRepository struct {
	queries *sqlc.Queries
}

func NewDriverRepository(queries *sqlc.Queries) DriverRepository {
	return &sqlcDriverRepository{queries: queries}
}

func (r *sqlcDriverRepository) Create(ctx context.Context, params CreateDriverParams) (*Driver, error) {
	driver, err := r.queries.CreateDriver(ctx, sqlc.CreateDriverParams{
		ID:            params.ID,
		LicenseNumber: params.LicenseNumber,
		VehicleType:   &params.VehicleType,
		VehicleAttrs:  params.VehicleAttrs,
		Status:        params.Status,
		IsVerified:    sqlc.BoolFromBool(params.IsVerified),
	})
	if err != nil {
		return nil, err
	}

	return r.mapDriverFromSqlc(driver), nil
}

func (r *sqlcDriverRepository) GetByID(ctx context.Context, id uuid.UUID) (*Driver, error) {
	driver, err := r.queries.GetDriverByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return r.mapDriverFromSqlc(driver), nil
}

func (r *sqlcDriverRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status core.DriverStatus) error {
	return r.queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: status.String(),
		ID:     id,
	})
}

func (r *sqlcDriverRepository) UpdateEarnings(ctx context.Context, id uuid.UUID, earnings float64) error {
	return r.queries.UpdateDriverStats(ctx, sqlc.UpdateDriverStatsParams{
		ID:            id,
		TotalEarnings: sqlc.NumericFromFloat(earnings),
	})
}

func (r *sqlcDriverRepository) GetAvailableNearby(ctx context.Context, params NearbyDriverParams) ([]Driver, error) {
	drivers, err := r.queries.FindNearbyDrivers(ctx, sqlc.FindNearbyDriversParams{
		StMakepoint:         params.Longitude,
		StMakepoint_2:       params.Latitude,
		VehicleType:         &params.VehicleType,
		Limit:               params.Limit,
		QwepgCatalognumeric: params.RadiusKm,
	})
	if err != nil {
		return nil, err
	}

	result := make([]Driver, len(drivers))
	for i, d := range drivers {
		result[i] = Driver{
			ID:            d.ID,
			VehicleType:   d.VehicleType,
			Status:        d.Status,
			TotalEarnings: sqlc.NumericToFloat(d.Rating),
		}
	}
	return result, nil
}

func (r *sqlcDriverRepository) mapDriverFromSqlc(driver sqlc.Driver) *Driver {
	return &Driver{
		ID:            driver.ID,
		LicenseNumber: driver.LicenseNumber,
		VehicleType:   driver.VehicleType,
		VehicleAttrs:  driver.VehicleAttrs.([]byte),
		Status:        driver.Status,
		IsVerified:    sqlc.BoolToBool(driver.IsVerified),
		TotalRides:    int(sqlc.Int4ToInt32(driver.TotalRides)),
		TotalEarnings: sqlc.NumericToFloat(driver.TotalEarnings),
		CreatedAt:     driver.CreatedAt,
		UpdatedAt:     driver.UpdatedAt,
	}
}

// sqlcDriverSessionRepository implements DriverSessionRepository using sqlc
type sqlcDriverSessionRepository struct {
	queries *sqlc.Queries
}

func NewDriverSessionRepository(queries *sqlc.Queries) DriverSessionRepository {
	return &sqlcDriverSessionRepository{queries: queries}
}

func (r *sqlcDriverSessionRepository) Create(ctx context.Context, driverID uuid.UUID) (*DriverSession, error) {
	session, err := r.queries.CreateDriverSession(ctx, driverID)
	if err != nil {
		return nil, err
	}

	return r.mapSessionFromSqlc(session), nil
}

func (r *sqlcDriverSessionRepository) GetCurrent(ctx context.Context, driverID uuid.UUID) (*DriverSession, error) {
	session, err := r.queries.GetCurrentDriverSession(ctx, driverID)
	if err != nil {
		return nil, err
	}

	return r.mapSessionFromSqlc(session), nil
}

func (r *sqlcDriverSessionRepository) End(ctx context.Context, id uuid.UUID, totalRides int, totalEarnings float64) (*DriverSession, error) {
	session, err := r.queries.EndDriverSession(ctx, sqlc.EndDriverSessionParams{
		ID:            id,
		TotalRides:    sqlc.Int4FromInt32(int32(totalRides)),
		TotalEarnings: sqlc.NumericFromFloat(totalEarnings),
	})
	if err != nil {
		return nil, err
	}

	return r.mapSessionFromSqlc(session), nil
}

func (r *sqlcDriverSessionRepository) UpdateEarnings(ctx context.Context, id uuid.UUID, earnings float64) error {
	return r.queries.UpdateSessionStats(ctx, sqlc.UpdateSessionStatsParams{
		ID:            id,
		TotalEarnings: sqlc.NumericFromFloat(earnings),
	})
}

func (r *sqlcDriverSessionRepository) mapSessionFromSqlc(session sqlc.DriverSession) *DriverSession {
	return &DriverSession{
		ID:            session.ID,
		DriverID:      session.DriverID,
		StartedAt:     session.StartedAt,
		EndedAt:       session.EndedAt,
		TotalRides:    int(sqlc.Int4ToInt32(session.TotalRides)),
		TotalEarnings: sqlc.NumericToFloat(session.TotalEarnings),
	}
}

// sqlcDriverLocationRepository implements DriverLocationRepository using sqlc
type sqlcDriverLocationRepository struct {
	queries *sqlc.Queries
}

func NewDriverLocationRepository(queries *sqlc.Queries) DriverLocationRepository {
	return &sqlcDriverLocationRepository{queries: queries}
}

func (r *sqlcDriverLocationRepository) Create(ctx context.Context, params CreateLocationParams) (*DriverLocation, error) {
	location, err := r.queries.CreateCoordinateForDriver(ctx, sqlc.CreateCoordinateForDriverParams{
		EntityID:  params.DriverID,
		Address:   "",
		Latitude:  sqlc.NumericFromFloat(params.Latitude),
		Longitude: sqlc.NumericFromFloat(params.Longitude),
	})
	if err != nil {
		return nil, err
	}

	return &DriverLocation{
		ID:        location.ID,
		DriverID:  location.EntityID,
		Latitude:  sqlc.NumericToFloat(location.Latitude),
		Longitude: sqlc.NumericToFloat(location.Longitude),
		CreatedAt: location.CreatedAt,
	}, nil
}

func (r *sqlcDriverLocationRepository) GetCurrent(ctx context.Context, driverID uuid.UUID) (*DriverLocation, error) {
	location, err := r.queries.GetDriverCurrentLocation(ctx, driverID)
	if err != nil {
		return nil, err
	}

	return &DriverLocation{
		ID:        location.ID,
		DriverID:  location.EntityID,
		Latitude:  sqlc.NumericToFloat(location.Latitude),
		Longitude: sqlc.NumericToFloat(location.Longitude),
		CreatedAt: location.CreatedAt,
	}, nil
}

func (r *sqlcDriverLocationRepository) MoveToHistory(ctx context.Context, driverID uuid.UUID) error {
	return r.queries.MarkDriverCoordinatesAsOld(ctx, driverID)
}

// sqlcTransactionalDriverRepository implements TransactionalDriverRepository
type sqlcTransactionalDriverRepository struct {
	db *pgxpool.Pool
}

func NewTransactionalDriverRepository(db *pgxpool.Pool) TransactionalDriverRepository {
	return &sqlcTransactionalDriverRepository{db: db}
}

func (r *sqlcTransactionalDriverRepository) BeginTx(ctx context.Context) (DriverTransaction, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	return &sqlcDriverTransaction{
		tx:      tx,
		queries: sqlc.New(r.db).WithTx(tx),
	}, nil
}

// sqlcDriverTransaction implements DriverTransaction
type sqlcDriverTransaction struct {
	tx      pgx.Tx
	queries *sqlc.Queries
}

func (t *sqlcDriverTransaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *sqlcDriverTransaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

func (t *sqlcDriverTransaction) DriverRepository() DriverRepository {
	return &sqlcDriverRepository{queries: t.queries}
}

func (t *sqlcDriverTransaction) DriverSessionRepository() DriverSessionRepository {
	return &sqlcDriverSessionRepository{queries: t.queries}
}

func (t *sqlcDriverTransaction) DriverLocationRepository() DriverLocationRepository {
	return &sqlcDriverLocationRepository{queries: t.queries}
}
