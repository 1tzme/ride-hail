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

func (s *DriverService) RegisterDriver(ctx context.Context, userID uuid.UUID, licenseNumber string, vehicleType string, vehicleAttrs map[string]interface{}) error {
	vehicleAttrsJSON, err := json.Marshal(vehicleAttrs)
	if err != nil {
		return fmt.Errorf("failed to marshal vehicle_attrs: %w", err)
	}

	_, err = s.queries.CreateDriver(ctx, sqlc.CreateDriverParams{
		ID:            userID,
		LicenseNumber: licenseNumber,
		VehicleType:   &vehicleType,
		VehicleAttrs:  vehicleAttrsJSON,
		Status:        core.DriverStatusOffline.String(),
		IsVerified:    sqlc.BoolFromBool(false),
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
		ID:     req.DriverID,
	})
	if err != nil {
		return uuid.Nil, err
	}

	err = statusOnline(ctx, qtx, req)
	if err != nil {
		return uuid.Nil, err
	}
	sessionID, err = createSession(ctx, qtx, req.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	return sessionID, nil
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

func (s *DriverService) StartRide(ctx context.Context, req domain.StartRideRequest) error {
	rideID, err := uuid.FromString(req.RideID)
	if err != nil {
		return fmt.Errorf("invalid ride_id: %w", err)
	}

	if err := s.spec.StartRide(ctx, req); err != nil {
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
	err = UpdateDriverStatus(ctx, qtx, req.DriverID, core.DriverStatusBusy)
	if err != nil {
		return err
	}

	err = qtx.UpdateRideStarted(ctx, rideID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	slog.Debug("Driver starting ride", slog.String("ride_id", rideID.String()), slog.String("driver_id", req.DriverID.String()), slog.Float64("latitude", req.Latitude), slog.Float64("longitude", req.Longitude))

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

	rideRecord, err := qtx.GetRideByID(ctx, req.RideID)
	if err != nil {
		return err
	}
	if rideRecord.VehicleType == nil {
		return fmt.Errorf("ride vehicle type is missing")
	}

	fareCalculator := ride.NewFareCalculator()
	finalFare, err := fareCalculator.CalculateFare(
		*rideRecord.VehicleType,
		req.ActualDistanceKm,
		float64(req.ActualDurationMinutes),
		1.0,
	)
	if err != nil {
		return err
	}

	err = completeRide(ctx, qtx, req.RideID, finalFare)
	if err != nil {
		return err
	}

	if err = UpdateDriverStatus(ctx, qtx, req.DriverID, core.DriverStatusAvailable); err != nil {
		return err
	}

	driverEarnings := finalFare * driverEarningsRate
	if err = updateDriverEarnings(ctx, qtx, req.DriverID, driverEarnings); err != nil {
		return err
	}

	now := time.Now().UTC()

	session, sessionErr := qtx.GetCurrentDriverSession(ctx, req.DriverID)
	if sessionErr == nil {
		if err = updateSessionEarnings(ctx, qtx, session.ID, driverEarnings); err != nil {
			return err
		}
	} else if !errors.Is(sessionErr, pgx.ErrNoRows) {
		return sessionErr
	}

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
