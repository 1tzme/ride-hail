package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/repository"
	"ride-hail/internal/services/driver/specification"
	ride_domain "ride-hail/internal/services/ride/domain"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/events"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

const driverEarningsRate = 0.8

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

func (s *DriverService) Online(ctx context.Context, req domain.OnlineRequest) (sessionID uuid.UUID, err error) {
	_, specErr := s.spec.Online(ctx, req)

	if specErr != nil {
		return uuid.Nil, fmt.Errorf("driver cannot go online: %w", specErr)
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	driverRepo := tx.DriverRepository()
	sessionRepo := tx.DriverSessionRepository()
	locationRepo := tx.DriverLocationRepository()

	// Update driver status to available
	err = driverRepo.UpdateStatus(ctx, req.DriverID, core.DriverStatusAvailable)
	if err != nil {
		return uuid.Nil, err
	}

	// Create driver location
	_, err = locationRepo.Create(ctx, repository.CreateLocationParams{
		DriverID:  req.DriverID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		return uuid.Nil, err
	}

	// Create driver session
	session, err := sessionRepo.Create(ctx, req.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	return session.ID, nil
}

func (s *DriverService) Offline(ctx context.Context, driverID uuid.UUID) (*domain.OfflineResponse, error) {
	if err := s.spec.Offline(ctx, driverID); err != nil {
		return nil, err
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	driverRepo := tx.DriverRepository()
	sessionRepo := tx.DriverSessionRepository()

	// Get current session
	session, err := sessionRepo.GetCurrent(ctx, driverID)
	if err != nil {
		return nil, err
	}

	// Calculate duration
	endedAt := time.Now()
	durationHours := endedAt.Sub(session.StartedAt).Hours()

	// End session
	endedSession, err := sessionRepo.End(ctx, session.ID, session.TotalRides, session.TotalEarnings)
	if err != nil {
		return nil, err
	}

	// Update driver status to offline
	if err := driverRepo.UpdateStatus(ctx, driverID, core.DriverStatusOffline); err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Build response
	return &domain.OfflineResponse{
		Status:    core.DriverStatusOffline.String(),
		SessionID: endedSession.ID,
		SessionSummary: &domain.SessionSummary{
			DurationHours:  durationHours,
			RidesCompleted: endedSession.TotalRides,
			Earnings:       endedSession.TotalEarnings,
		},
		Message: "You are now offline",
	}, nil
}

func (s *DriverService) Location(ctx context.Context, args domain.LocationUpdateRequest) (id uuid.UUID, err error) {
	if err := s.spec.UpdateLocation(ctx, args); err != nil {
		return uuid.Nil, err
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	locationRepo := tx.DriverLocationRepository()

	// Move current location to history
	err = locationRepo.MoveToHistory(ctx, args.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	// Create new location
	location, err := locationRepo.Create(ctx, repository.CreateLocationParams{
		DriverID:  args.DriverID,
		Latitude:  args.Latitude,
		Longitude: args.Longitude,
	})
	if err != nil {
		return uuid.Nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	return location.ID, nil
}

func (s *DriverService) StartRide(ctx context.Context, req domain.StartRideRequest) error {
	rideID, err := uuid.FromString(req.RideID)
	if err != nil {
		return fmt.Errorf("invalid ride_id: %w", err)
	}

	if err := s.spec.StartRide(ctx, req); err != nil {
		return err
	}

	// Use legacy transaction for now since we need to update both driver and ride
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qtx := s.queries.WithTx(tx)

	// Update driver status to busy
	err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusBusy.String(),
		ID:     req.DriverID,
	})
	if err != nil {
		return err
	}

	// Update ride status
	err = qtx.UpdateRideStarted(ctx, rideID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	slog.Debug("Driver starting ride", slog.String("ride_id", rideID.String()), slog.String("driver_id", req.DriverID.String()), slog.Float64("latitude", req.Latitude), slog.Float64("longitude", req.Longitude))

	// Publish ride started event
	rideStartedEvent := events.RideStartedEvent{
		RideID:    rideID,
		DriverID:  req.DriverID,
		Timestamp: now,
	}
	slog.Debug("Publishing ride started event", slog.Any("event", rideStartedEvent))

	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.status.%s", core.RideStatusInProgress.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        rideStartedEvent.Payload(),
		},
	})
	if err != nil {
		return err
	}
	slog.Debug("Published ride started event", slog.Any("event", rideStartedEvent))

	// Publish driver status change event
	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    rideID,
		OldStatus: core.DriverStatusAvailable.String(),
		NewStatus: core.DriverStatusBusy.String(),
		DriverID:  &req.DriverID,
		Timestamp: now,
	}
	slog.Debug("Publishing driver status change event", slog.Any("event", driverStatusEvent))
	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", req.DriverID.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        driverStatusEvent.Payload(),
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *DriverService) Complete(ctx context.Context, req domain.CompleteRideRequest) error {
	if err := s.spec.CompleteRide(ctx, req); err != nil {
		return err
	}

	// Use legacy transaction for now since we need to update both driver and ride
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qtx := s.queries.WithTx(tx)

	// Get ride record to calculate fare
	rideRecord, err := qtx.GetRideByID(ctx, req.RideID)
	if err != nil {
		return err
	}
	if rideRecord.VehicleType == nil {
		return fmt.Errorf("ride vehicle type is missing")
	}

	// Calculate final fare
	fareCalculator := ride_domain.NewFareCalculator()
	finalFare, err := fareCalculator.CalculateFare(
		*rideRecord.VehicleType,
		req.ActualDistanceKm,
		float64(req.ActualDurationMinutes),
		1.0,
	)
	if err != nil {
		return err
	}

	// Complete ride
	err = qtx.UpdateRideCompleted(ctx, sqlc.UpdateRideCompletedParams{
		ID:        req.RideID,
		FinalFare: sqlc.NumericFromFloat(finalFare),
	})
	if err != nil {
		return err
	}

	// Update driver status to available
	if err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusAvailable.String(),
		ID:     req.DriverID,
	}); err != nil {
		return err
	}

	// Calculate driver earnings
	driverEarnings := finalFare * driverEarningsRate
	err = qtx.UpdateDriverStats(ctx, sqlc.UpdateDriverStatsParams{
		ID:            req.DriverID,
		TotalEarnings: sqlc.NumericFromFloat(driverEarnings),
	})
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	// Update session earnings if session exists
	session, sessionErr := qtx.GetCurrentDriverSession(ctx, req.DriverID)
	if sessionErr == nil {
		err = qtx.UpdateSessionStats(ctx, sqlc.UpdateSessionStatsParams{
			ID:            session.ID,
			TotalEarnings: sqlc.NumericFromFloat(driverEarnings),
		})
		if err != nil {
			return err
		}
	} else if !errors.Is(sessionErr, pgx.ErrNoRows) {
		return sessionErr
	}

	// Publish ride completed event
	rideCompletedEvent := events.RideCompletedEvent{
		RideID:    req.RideID,
		DriverID:  req.DriverID,
		FinalFare: finalFare,
		Timestamp: now,
	}
	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.status.%s", core.RideStatusCompleted.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        rideCompletedEvent.Payload(),
		},
	})
	if err != nil {
		return err
	}

	// Publish driver status change event
	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    req.RideID,
		OldStatus: core.DriverStatusBusy.String(),
		NewStatus: core.DriverStatusAvailable.String(),
		DriverID:  &req.DriverID,
		Timestamp: now,
	}
	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", req.DriverID.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        driverStatusEvent.Payload(),
		},
	})
	if err != nil {
		return err
	}

	return nil
}
