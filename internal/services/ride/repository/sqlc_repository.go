package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sqlcRideRepository implements RideRepository using sqlc
type sqlcRideRepository struct {
	queries *sqlc.Queries
	tx      pgx.Tx
}

// NewRideRepository creates a new RideRepository
func NewRideRepository(queries *sqlc.Queries) RideRepository {
	return &sqlcRideRepository{queries: queries}
}

func (r *sqlcRideRepository) Create(ctx context.Context, params CreateRideParams) (*Ride, error) {
	ride, err := r.queries.CreateRide(ctx, sqlc.CreateRideParams{
		RideNumber:               params.RideNumber,
		PassengerID:              params.PassengerID,
		VehicleType:              &params.VehicleType,
		EstimatedFare:            sqlc.NumericFromFloat(params.EstimatedFare),
		PickupCoordinateID:       params.PickupCoordinateID,
		DestinationCoordinateID:  params.DestinationCoordinateID,
		EstimatedDistanceKm:      sqlc.NumericFromFloat(params.EstimatedDistanceKm),
		EstimatedDurationMinutes: sqlc.Int4FromInt32(int32(params.EstimatedDurationMinutes)),
	})
	if err != nil {
		return nil, err
	}

	return &Ride{
		ID:                      ride.ID,
		RideNumber:              ride.RideNumber,
		PassengerID:             ride.PassengerID,
		Status:                  ride.Status,
		EstimatedFare:           sqlc.NumericToFloat(ride.EstimatedFare),
		EstimatedDistanceKm:     sqlc.NumericToFloat(ride.EstimatedDistanceKm),
		PickupCoordinateID:      params.PickupCoordinateID,
		DestinationCoordinateID: params.DestinationCoordinateID,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}, nil
}

func (r *sqlcRideRepository) GetByID(ctx context.Context, id uuid.UUID) (*Ride, error) {
	ride, err := r.queries.GetRideByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &Ride{
		ID:                  ride.ID,
		RideNumber:          ride.RideNumber,
		PassengerID:         ride.PassengerID,
		DriverID:            ride.DriverID,
		Status:              ride.Status,
		VehicleType:         ride.VehicleType,
		EstimatedFare:       sqlc.NumericToFloat(ride.EstimatedFare),
		EstimatedDistanceKm: sqlc.NumericToFloat(ride.EstimatedDistanceKm),
		RequestedAt:         ride.CreatedAt,
		CreatedAt:           ride.CreatedAt,
		UpdatedAt:           ride.UpdatedAt,
	}, nil
}

func (r *sqlcRideRepository) Cancel(ctx context.Context, id uuid.UUID, reason string) (*Ride, error) {
	ride, err := r.queries.CancelRide(ctx, sqlc.CancelRideParams{
		ID:                 id,
		CancellationReason: &reason,
	})
	if err != nil {
		return nil, err
	}

	return &Ride{
		ID:                  ride.ID,
		RideNumber:          ride.RideNumber,
		PassengerID:         ride.PassengerID,
		Status:              ride.Status,
		VehicleType:         ride.VehicleType,
		EstimatedFare:       sqlc.NumericToFloat(ride.EstimatedFare),
		EstimatedDistanceKm: sqlc.NumericToFloat(ride.EstimatedDistanceKm),
		CancelledAt:         ride.CancelledAt,
		CancellationReason:  &reason,
		UpdatedAt:           ride.UpdatedAt,
	}, nil
}

func (r *sqlcRideRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		Status: &status,
		ID:     id,
	})
}

func (r *sqlcRideRepository) UpdateDriver(ctx context.Context, id uuid.UUID, driverID uuid.UUID, status string) error {
	return r.queries.UpdateRideDriver(ctx, sqlc.UpdateRideDriverParams{
		ID:       id,
		DriverID: &driverID,
		Status:   &status,
	})
}

func (r *sqlcRideRepository) UpdateStarted(ctx context.Context, id uuid.UUID) error {
	return r.queries.UpdateRideStarted(ctx, id)
}

func (r *sqlcRideRepository) Complete(ctx context.Context, id uuid.UUID, finalFare float64) error {
	return r.queries.UpdateRideCompleted(ctx, sqlc.UpdateRideCompletedParams{
		ID:        id,
		FinalFare: sqlc.NumericFromFloat(finalFare),
	})
}

func (r *sqlcRideRepository) CancelTimedOut(ctx context.Context) error {
	return r.queries.CancelRidesByTimeout(ctx)
}

func (r *sqlcRideRepository) IncrementRideCounter(ctx context.Context, date time.Time) (int64, error) {
	counter, err := r.queries.IncrementRideCounter(ctx, date)
	if err != nil {
		return 0, err
	}
	return int64(counter.Counter), nil
}

func (r *sqlcRideRepository) mapRideFromSqlc(ride sqlc.Ride) *Ride {
	result := &Ride{
		ID:                      ride.ID,
		RideNumber:              ride.RideNumber,
		PassengerID:             ride.PassengerID,
		Status:                  ride.Status,
		VehicleType:             ride.VehicleType,
		EstimatedFare:           sqlc.NumericToFloat(ride.EstimatedFare),
		PickupCoordinateID:      ride.PickupCoordinateID,
		DestinationCoordinateID: ride.DestinationCoordinateID,
		EstimatedDistanceKm:     sqlc.NumericToFloat(ride.EstimatedDistanceKm),
		CancellationReason:      ride.CancellationReason,
		CreatedAt:               ride.CreatedAt,
		UpdatedAt:               ride.UpdatedAt,
	}

	// Handle nullable DriverID - in the model it's uuid.UUID, check if it's zero
	if !ride.DriverID.IsZero() {
		result.DriverID = &ride.DriverID
	}

	// Handle nullable RequestedAt
	if ride.RequestedAt != nil {
		result.RequestedAt = *ride.RequestedAt
	}

	// Handle other nullable timestamps
	result.AcceptedAt = ride.MatchedAt
	result.StartedAt = ride.StartedAt
	result.CompletedAt = ride.CompletedAt
	result.CancelledAt = ride.CancelledAt

	// Handle ActualFare
	finalFare := sqlc.NumericToFloat(ride.FinalFare)
	if finalFare > 0 {
		result.ActualFare = &finalFare
	}

	// Handle EstimatedDurationMinutes
	if ride.EstimatedDurationMinutes.Valid {
		minutes := int(sqlc.Int4ToInt32(ride.EstimatedDurationMinutes))
		result.EstimatedDurationMinutes = &minutes
	}

	return result
}

// sqlcCoordinateRepository implements CoordinateRepository using sqlc
type sqlcCoordinateRepository struct {
	queries *sqlc.Queries
}

func NewCoordinateRepository(queries *sqlc.Queries) CoordinateRepository {
	return &sqlcCoordinateRepository{queries: queries}
}

func (r *sqlcCoordinateRepository) Create(ctx context.Context, params CreateCoordinateParams) (*Coordinate, error) {
	coord, err := r.queries.CreateCoordinate(ctx, sqlc.CreateCoordinateParams{
		EntityID:   params.EntityID,
		EntityType: params.EntityType,
		Address:    params.Address,
		Latitude:   sqlc.NumericFromFloat(params.Latitude),
		Longitude:  sqlc.NumericFromFloat(params.Longitude),
	})
	if err != nil {
		return nil, err
	}

	return &Coordinate{
		ID:        coord.ID,
		EntityID:  coord.EntityID,
		Address:   coord.Address,
		Latitude:  sqlc.NumericToFloat(coord.Latitude),
		Longitude: sqlc.NumericToFloat(coord.Longitude),
		CreatedAt: coord.CreatedAt,
	}, nil
}

// sqlcRideEventRepository implements RideEventRepository using sqlc
type sqlcRideEventRepository struct {
	queries *sqlc.Queries
}

func NewRideEventRepository(queries *sqlc.Queries) RideEventRepository {
	return &sqlcRideEventRepository{queries: queries}
}

func (r *sqlcRideEventRepository) Create(ctx context.Context, params CreateRideEventParams) error {
	return r.queries.CreateRideEvent(ctx, sqlc.CreateRideEventParams{
		RideID:    params.RideID,
		EventType: params.EventType,
		EventData: json.RawMessage(params.EventData),
	})
}

// sqlcTransactionalRepository implements TransactionalRepository
type sqlcTransactionalRepository struct {
	db *pgxpool.Pool
}

func NewTransactionalRepository(db *pgxpool.Pool) TransactionalRepository {
	return &sqlcTransactionalRepository{db: db}
}

func (r *sqlcTransactionalRepository) BeginTx(ctx context.Context) (Transaction, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	return &sqlcTransaction{
		tx:      tx,
		queries: sqlc.New(r.db).WithTx(tx),
	}, nil
}

// sqlcTransaction implements Transaction
type sqlcTransaction struct {
	tx      pgx.Tx
	queries *sqlc.Queries
}

func (t *sqlcTransaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *sqlcTransaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

func (t *sqlcTransaction) RideRepository() RideRepository {
	return &sqlcRideRepository{queries: t.queries, tx: t.tx}
}

func (t *sqlcTransaction) CoordinateRepository() CoordinateRepository {
	return &sqlcCoordinateRepository{queries: t.queries}
}

func (t *sqlcTransaction) RideEventRepository() RideEventRepository {
	return &sqlcRideEventRepository{queries: t.queries}
}
