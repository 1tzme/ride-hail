package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/specification"
	"ride-hail/internal/services/ride"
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
	db        *pgxpool.Pool
	queries   *sqlc.Queries
	publisher *mq.Publisher
	spec      *specification.DriverSpecification
}

func NewDriverService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher) *DriverService {
	return &DriverService{
		db:        db,
		queries:   queries,
		publisher: publisher,
		spec:      specification.NewDriverSpecification(queries),
	}
}

func (s *DriverService) RegisterDriver(ctx context.Context, arg domain.RegisterDriverInput) error {
	if err := arg.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	vehicleAttrsJSON, err := json.Marshal(arg.VehicleAttrs)
	if err != nil {
		return fmt.Errorf("failed to marshal vehicle_attrs: %w", err)
	}

	_, err = s.queries.CreateDriver(ctx, sqlc.CreateDriverParams{
		ID:            arg.UserID,
		LicenseNumber: arg.LicenseNumber,
		VehicleType:   &arg.VehicleType,
		VehicleAttrs:  vehicleAttrsJSON,
		Status:        core.DriverStatusOffline.String(),
		IsVerified:    sqlc.BoolFromBool(false),
	})
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	return nil
}

func (s *DriverService) Online(ctx context.Context, arg domain.OnlineRequest) (session uuid.UUID, err error) {
	_, specErr := s.spec.Online(ctx, arg)

	if specErr != nil {
		return uuid.Nil, fmt.Errorf("driver cannot go online: %w", specErr)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()
	qtx := s.queries.WithTx(tx)

	err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusAvailable.String(),
		ID:     arg.DriverID,
	})
	if err != nil {
		return uuid.Nil, err
	}

	err = statusOnline(ctx, qtx, arg)
	if err != nil {
		return uuid.Nil, err
	}
	session, err = createSession(ctx, qtx, arg.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	return session, nil
}

func (s *DriverService) Offline(ctx context.Context, driverID uuid.UUID) (*domain.OfflineResponse, error) {
	if err := s.spec.Offline(ctx, driverID); err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// 1️⃣ получить активную сессию
	session, err := qtx.GetCurrentDriverSession(ctx, driverID)
	if err != nil {
		return nil, err
	}

	// 2️⃣ посчитать длительность
	endedAt := time.Now()
	durationHours := endedAt.Sub(session.StartedAt).Hours()

	// 3️⃣ закрыть сессию
	endedSession, err := qtx.EndDriverSession(ctx, sqlc.EndDriverSessionParams{
		ID:            session.ID,
		TotalRides:    session.TotalRides,
		TotalEarnings: session.TotalEarnings,
	})
	if err != nil {
		return nil, err
	}

	// 4️⃣ обновить статус драйвера
	status := core.DriverStatusOffline.String()
	if err := qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: status,
		ID:     driverID,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// 5️⃣ собрать response
	return &domain.OfflineResponse{
		Status:    core.DriverStatusOffline.String(),
		SessionID: endedSession.ID,
		SessionSummary: &domain.SessionSummary{
			DurationHours:  durationHours,
			RidesCompleted: int(sqlc.Int4ToInt32(endedSession.TotalRides)),
			Earnings:       NumericToFloat(endedSession.TotalEarnings),
		},
		Message: "You are now offline",
	}, nil
}

func (s *DriverService) Location(ctx context.Context, args domain.LocationUpdateRequest) (id uuid.UUID, err error) {
	if err := s.spec.UpdateLocation(ctx, args); err != nil {
		return uuid.Nil, err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()
	qtx := s.queries.WithTx(tx)
	err = moveLocationToHistory(ctx, qtx, args)
	if err != nil {
		return uuid.Nil, err
	}
	id, err = createCoordinatesRecord(ctx, qtx, args)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *DriverService) StartRide(ctx context.Context, args domain.StartRideInput) error {
	if err := s.spec.StartRide(ctx, args); err != nil {
		return err
	}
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
	err = UpdateDriverStatus(ctx, qtx, args.DriverID, core.DriverStatusBusy)
	if err != nil {
		return err
	}

	err = qtx.UpdateRideStarted(ctx, args.RideID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	slog.Debug("Driver starting ride", slog.String("ride_id", args.RideID.String()), slog.String("driver_id", args.DriverID.String()), slog.Float64("latitude", args.Latitude), slog.Float64("longitude", args.Longitude))

	rideStartedEvent := events.RideStartedEvent{
		RideID:    args.RideID,
		DriverID:  args.DriverID,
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

	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    args.RideID,
		OldStatus: core.DriverStatusAvailable.String(),
		NewStatus: core.DriverStatusBusy.String(),
		DriverID:  &args.DriverID,
		Timestamp: now,
	}
	slog.Debug("Publishing driver status change event", slog.Any("event", driverStatusEvent))
	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", args.DriverID.String()),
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

func (s *DriverService) Complete(ctx context.Context, args domain.CompleteRideInput) error {
	if err := s.spec.CompleteRide(ctx, args); err != nil {
		return err
	}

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

	rideRecord, err := qtx.GetRideByID(ctx, args.RideID)
	if err != nil {
		return err
	}
	if rideRecord.VehicleType == nil {
		return fmt.Errorf("ride vehicle type is missing")
	}

	fareCalculator := ride.NewFareCalculator()
	finalFare, err := fareCalculator.CalculateFare(
		*rideRecord.VehicleType,
		args.ActualDistanceKm,
		float64(args.ActualDurationMinutes),
		1.0,
	)
	if err != nil {
		return err
	}

	err = completeRide(ctx, qtx, args.RideID, finalFare)
	if err != nil {
		return err
	}

	if err = UpdateDriverStatus(ctx, qtx, args.DriverID, core.DriverStatusAvailable); err != nil {
		return err
	}

	driverEarnings := finalFare * driverEarningsRate
	if err = updateDriverEarnings(ctx, qtx, args.DriverID, driverEarnings); err != nil {
		return err
	}

	now := time.Now().UTC()

	session, sessionErr := qtx.GetCurrentDriverSession(ctx, args.DriverID)
	if sessionErr == nil {
		if err = updateSessionEarnings(ctx, qtx, session.ID, driverEarnings); err != nil {
			return err
		}
	} else if !errors.Is(sessionErr, pgx.ErrNoRows) {
		return sessionErr
	}

	rideCompletedEvent := events.RideCompletedEvent{
		RideID:    args.RideID,
		DriverID:  args.DriverID,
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

	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    args.RideID,
		OldStatus: core.DriverStatusBusy.String(),
		NewStatus: core.DriverStatusAvailable.String(),
		DriverID:  &args.DriverID,
		Timestamp: now,
	}
	err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", args.DriverID.String()),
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
