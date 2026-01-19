package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/specification"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/events"
	sharedmodels "ride-hail/internal/shared/shared_models"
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
		IsVerified:    sqlc.BoolFromBool(true),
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

type OfflineResponse struct {
	Status         string         `json:"status"`
	SessionID      uuid.UUID      `json:"session_id"`
	SessionSummary SessionSummary `json:"session_summary,omitempty"`
	Message        string         `json:"message"`
}
type SessionSummary struct {
	DurationHours  float64 `json:"duration_hours"`
	RidesCompleted int     `json:"rides_completed"`
	Earnings       float64 `json:"earnings"`
}

func (s *DriverService) Offline(ctx context.Context, driverID uuid.UUID) (OfflineResponse, error) {
	if err := s.spec.Offline(ctx, driverID); err != nil {
		return OfflineResponse{}, err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return OfflineResponse{}, err
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qtx := s.queries.WithTx(tx)
	res, err := endedSession(ctx, qtx, driverID)
	if err != nil {
		return OfflineResponse{}, err
	}

	if err := statusOffline(ctx, qtx, driverID); err != nil {
		return OfflineResponse{}, err
	}

	return res, nil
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
	if args.RideID != nil && !args.RideID.IsZero() {
		var locationUpdateEvent events.DriverLocationUpdatedEvent
		var location sharedmodels.Location
		location.Latitude = args.Latitude
		location.Longitude = args.Longitude
		location.Address = args.Address
		locationUpdateEvent.DriverID = args.DriverID
		locationUpdateEvent.Location = location
		locationUpdateEvent.Timestamp = time.Now().UTC()
		locationUpdateEvent.RideID = *args.RideID
		err = s.publisher.Publish(ctx, mq.PublishArgs{
			Exchange: "location_fanout",
			RouteKey: "location_updates",
			Message: amqp.Publishing{
				ContentType: "application/json",
				Body:        locationUpdateEvent.Payload(),
			},
		})
		if err != nil {
			return uuid.Nil, err
		}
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

	rideStartedEvent := events.RideStartedEvent{
		RideID:    args.RideID,
		DriverID:  args.DriverID,
		Timestamp: now,
	}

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

	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    args.RideID,
		OldStatus: core.DriverStatusAvailable.String(),
		NewStatus: core.DriverStatusBusy.String(),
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

	t , err := core.GetFromStringVehicleType(*rideRecord.VehicleType)
	if err != nil {
		return err
	}

	finalFare := ride.CalculateFare(t, args.ActualDistanceKm, args.ActualDurationMinutes)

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

	return nil
}
