package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"time"

	"ride-hail/internal/services/ride/models"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/events"
	sharedmodels "ride-hail/internal/shared/shared_models"
	"ride-hail/pkg/geo"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

// type RideEventPublisher = mq.RideEventPublisher

type RideService struct {
	queries      *sqlc.Queries
	db           *pgxpool.Pool
	publisher    *mq.Publisher
	consumer     *amqp091.Connection
	stateMachine *RideStateMachine
}

func NewRideService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher, consumer *amqp091.Connection) *RideService {
	return &RideService{
		db:           db,
		queries:      queries,
		publisher:    publisher,
		consumer:     consumer,
		stateMachine: &RideStateMachine{},
	}
}

func (r *RideService) NewRideEventConsumer() *RideEventConsumer {
	return NewRideEventConsumer(r.db, r.queries, r.consumer)
}

func (r *RideService) StartTicker(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.queries.CancelRidesByTimeout(ctx); err != nil {
				slog.Error("Failed to cancel timed-out rides", slog.String("error", err.Error()))
			}
		}
	}
}

func (s *RideService) CreateRide(ctx context.Context, req models.CreateRideRequest) (models.CreateRideResponse, error) {
	distanceKm := geo.Distance(req.PickupLat, req.PickupLng, req.DestLat, req.DestLng)
	durationMin := (distanceKm / 30) * 60.0

	estimatedFare := EstimateFare(req.VehicleType, distanceKm)
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.CreateRideResponse{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qTx := s.queries.WithTx(tx)

	counter, err := qTx.IncrementRideCounter(ctx, time.Now().UTC())
	ride_number := s.generateRideNumber(time.Now().UTC(), int(counter.Counter))

	if err != nil {
		return models.CreateRideResponse{}, fmt.Errorf("failed to increment counter: %w", err)
	}
	pickup, err := createCoordinatesRecord(ctx, qTx, req)

	if err != nil {
		return models.CreateRideResponse{}, err
	}

	destination, err := createCoordinatesRecord(ctx, qTx, req)
	if err != nil {
		return models.CreateRideResponse{}, err
	}

	vehicleType := req.VehicleType.String()

	ride, err := qTx.CreateRide(ctx, sqlc.CreateRideParams{
		RideNumber:               ride_number,
		PassengerID:              req.PassengerID,
		VehicleType:              &vehicleType,
		EstimatedFare:            sqlc.NumericFromFloat(estimatedFare),
		PickupCoordinateID:       &pickup,
		DestinationCoordinateID:  &destination,
		EstimatedDistanceKm:      sqlc.NumericFromFloat(distanceKm),
		EstimatedDurationMinutes: sqlc.Int4FromInt32(int32(durationMin)),
	})
	if err != nil {
		return models.CreateRideResponse{}, err
	}

	err = qTx.CreateRideEvent(ctx, sqlc.CreateRideEventParams{
		RideID:    ride.ID,
		EventType: core.RideEventRequested.String(),
		EventData: json.RawMessage(`{"status":"REQUESTED"}`),
	})
	if err != nil {
		return models.CreateRideResponse{}, err
	}
	mxDist := req.MaxDistanceKm
	if mxDist == 0 {
		mxDist = 10
	}

	rideRequestEvent := events.RideRequestedEvent{
		RideID:      ride.ID,
		RideNumber:  ride.RideNumber,
		PassengerID: req.PassengerID,
		PickupLocation: sharedmodels.Location{
			Address:   req.PickupAddress,
			Latitude:  req.PickupLat,
			Longitude: req.PickupLng,
		},
		DestinationLocation: sharedmodels.Location{
			Address:   req.DestAddress,
			Latitude:  req.DestLat,
			Longitude: req.DestLng,
		},
		VehicleType:    req.VehicleType,
		EstimatedFare:  estimatedFare,
		MaxDistanceKm:  mxDist,
		TimeoutSeconds: 120,
		Timestamp:      time.Now().UTC(),
	}
	if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.request.%s", req.VehicleType.String()),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        rideRequestEvent.Payload(),
		},
	}); pubErr != nil {
		log.Printf("Warning: failed to publish ride request event: %v", pubErr)
	}

	return models.CreateRideResponse{
		RideID:                   ride.ID.String(),
		RideNumber:               ride.RideNumber,
		Status:                   *ride.Status,
		EstimatedFare:            estimatedFare,
		EstimatedDurationMinutes: int(durationMin),
		EstimatedDistanceKm:      distanceKm,
	}, nil
}

func (s *RideService) generateRideNumber(date time.Time, counter int) string {
	datePart := date.Format("20060102")
	seq := fmt.Sprintf("%03d", counter)
	return fmt.Sprintf("RIDE_%s_%s", datePart, seq)
}

func (s *RideService) CancelRide(ctx context.Context, rideID uuid.UUID, passengerID uuid.UUID, reason string) (models.CancelRideResponse, error) {
	ride, err := s.queries.GetRideByID(ctx, rideID)

	if err != nil {
		return models.CancelRideResponse{}, fmt.Errorf("ride not found: %w", err)
	}

	// Check if the ride belongs to the passenger
	if ride.PassengerID != passengerID {
		return models.CancelRideResponse{}, fmt.Errorf("unauthorized: ride does not belong to passenger")
	}

	// Check if ride is already cancelled or completed
	if ride.Status != nil {
		if *ride.Status == "CANCELLED" {
			return models.CancelRideResponse{}, fmt.Errorf("ride is already cancelled")
		}
		if *ride.Status == "COMPLETED" {
			return models.CancelRideResponse{}, fmt.Errorf("cannot cancel completed ride")
		}
	}

	// Begin transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.CancelRideResponse{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qTx := s.queries.WithTx(tx)

	cancelledRide, err := qTx.CancelRide(ctx, sqlc.CancelRideParams{
		ID:                 rideID,
		CancellationReason: &reason,
	})
	if err != nil {
		return models.CancelRideResponse{}, fmt.Errorf("failed to cancel ride: %w", err)
	}

	err = qTx.CreateRideEvent(ctx, sqlc.CreateRideEventParams{
		RideID:    rideID,
		EventType: core.RideEventCancelled.String(),
		EventData: json.RawMessage(fmt.Sprintf(`{"status":"CANCELLED","reason":"%s"}`, reason)),
	})
	if err != nil {
		return models.CancelRideResponse{}, fmt.Errorf("failed to create ride event: %w", err)
	}

	if ride.DriverID != nil && !ride.DriverID.IsZero() {
		err = qTx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusAvailable.String(),
			ID:     *ride.DriverID,
		})
		if err != nil {
			log.Printf("Warning: failed to update driver status after cancellation: %v", err)
		}
	}

	rideCancelledEvent := events.RideCancelledEvent{
		RideID:             cancelledRide.ID,
		CancellationReason: reason,
		Timestamp:          time.Now().UTC(),
	}

	if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: "ride.status.CANCELLED",
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        rideCancelledEvent.Payload(),
		},
	}); pubErr != nil {
		log.Printf("Warning: failed to publish ride cancelled event: %v", pubErr)
	}

	return models.CancelRideResponse{
		RideID: rideID.String(),
		Status: "CANCELLED",
	}, nil
}
