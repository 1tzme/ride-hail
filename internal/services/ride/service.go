package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"time"

	"ride-hail/internal/services/ride/repository"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/geo"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

// type RideEventPublisher = mq.RideEventPublisher

type RideService struct {
	// Legacy - to be removed
	queries *sqlc.Queries
	db      *pgxpool.Pool

	// New repository-based architecture
	txRepo         repository.TransactionalRepository
	rideRepo       repository.RideRepository
	coordinateRepo repository.CoordinateRepository
	rideEventRepo  repository.RideEventRepository

	publisher    *mq.Publisher
	consumer     *amqp091.Connection
	stateMachine *RideStateMachine
}

func NewRideService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher, consumer *amqp091.Connection) *RideService {
	return &RideService{
		db:             db,
		queries:        queries,
		txRepo:         repository.NewTransactionalRepository(db),
		rideRepo:       repository.NewRideRepository(queries),
		coordinateRepo: repository.NewCoordinateRepository(queries),
		rideEventRepo:  repository.NewRideEventRepository(queries),
		publisher:      publisher,
		consumer:       consumer,
		stateMachine:   &RideStateMachine{},
	}
}

func (r *RideService) NewRideEventConsumer() *RideEventConsumer {
	return NewRideEventConsumer(r.db, r.queries, r.consumer)
}

// StartTicker runs a periodic task to cancel timed-out rides
// It checks every 30 seconds for rides that have been in REQUESTED status for more than 2 minutes
func (r *RideService) StartTicker(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	slog.Info("Ride timeout checker started", slog.Duration("interval", 30*time.Second))

	for {
		select {
		case <-ctx.Done():
			slog.Info("Ride timeout checker stopped")
			return
		case <-ticker.C:
			if err := r.rideRepo.CancelTimedOut(ctx); err != nil {
				slog.Error("Failed to cancel timed-out rides", slog.String("error", err.Error()))
			}
		}
	}
}

type RideRate struct {
	Base   float64
	PerKm  float64
	PerMin float64
}

type rideRequestPayload struct {
	RideID                   string              `json:"ride_id"`
	RideNumber               string              `json:"ride_number"`
	PickupLocation           rideRequestLocation `json:"pickup_location"`
	DestinationLocation      rideRequestLocation `json:"destination_location"`
	RideType                 string              `json:"ride_type"`
	EstimatedFare            float64             `json:"estimated_fare"`
	EstimatedDurationMinutes int                 `json:"estimated_duration_minutes"`
	MaxDistanceKm            float64             `json:"max_distance_km"`
	TimeoutSeconds           int                 `json:"timeout_seconds"`
	CorrelationID            string              `json:"correlation_id"`
}

type rideRequestLocation struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address"`
}

var Rates = map[string]RideRate{
	"ECONOMY": {500, 100, 50},
	"PREMIUM": {800, 120, 60},
	"XL":      {1000, 150, 75},
}

func (r *RideService) calculateFare(rideType string, km float64, minutes int) float64 {
	rate := Rates[rideType]
	return rate.Base +
		(km * rate.PerKm) +
		(float64(minutes) * rate.PerMin)
}

type CreateRideResponse struct {
	RideID                   string  `json:"ride_id"`
	RideNumber               string  `json:"ride_number"`
	Status                   string  `json:"status"`
	EstimatedFare            float64 `json:"estimated_fare"`
	EstimatedDurationMinutes int     `json:"estimated_duration_minutes"`
	EstimatedDistanceKm      float64 `json:"estimated_distance_km"`
}

func (s *RideService) CreateRide(ctx context.Context, req CreateRideRequest) (CreateRideResponse, error) {
	distanceKm := geo.Distance(req.PickupLat, req.PickupLng, req.DestLat, req.DestLng)
	durationMin := int(distanceKm * 3)

	fare := s.calculateFare(req.VehicleType, distanceKm, durationMin)

	// Begin transaction using repository
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return CreateRideResponse{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	// Get transaction-aware repositories
	rideRepo := tx.RideRepository()
	coordRepo := tx.CoordinateRepository()
	eventRepo := tx.RideEventRepository()

	// Increment counter
	counter, err := rideRepo.IncrementRideCounter(ctx, time.Now().UTC())
	if err != nil {
		return CreateRideResponse{}, fmt.Errorf("failed to increment counter: %w", err)
	}

	ride_number := s.generateRideNumber(time.Now().UTC(), int(counter))

	log.Printf("Passenger entity type: %s", core.UserRolePassenger.String())

	// Create pickup coordinate
	pickup, err := coordRepo.Create(ctx, repository.CreateCoordinateParams{
		EntityID:   req.PassengerID,
		EntityType: strings.ToLower(core.UserRolePassenger.String()),
		Address:    req.PickupAddress,
		Latitude:   req.PickupLat,
		Longitude:  req.PickupLng,
	})
	if err != nil {
		return CreateRideResponse{}, err
	}

	// Create destination coordinate
	destination, err := coordRepo.Create(ctx, repository.CreateCoordinateParams{
		EntityID:   req.PassengerID,
		EntityType: strings.ToLower(core.UserRolePassenger.String()),
		Address:    req.DestAddress,
		Latitude:   req.DestLat,
		Longitude:  req.DestLng,
	})
	if err != nil {
		return CreateRideResponse{}, err
	}

	// Create ride
	ride, err := rideRepo.Create(ctx, repository.CreateRideParams{
		RideNumber:               ride_number,
		PassengerID:              req.PassengerID,
		VehicleType:              req.VehicleType,
		EstimatedFare:            fare,
		PickupCoordinateID:       pickup.ID,
		DestinationCoordinateID:  destination.ID,
		EstimatedDistanceKm:      distanceKm,
		EstimatedDurationMinutes: durationMin,
	})
	if err != nil {
		return CreateRideResponse{}, err
	}

	// Create ride event
	eventData := []byte(`{"status":"REQUESTED"}`)
	err = eventRepo.Create(ctx, repository.CreateRideEventParams{
		RideID:    ride.ID,
		EventType: core.RideEventRequested.String(),
		EventData: eventData,
	})
	if err != nil {
		return CreateRideResponse{}, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return CreateRideResponse{}, err
	}

	// Publish ride request event to RabbitMQ for driver matching
	if s.publisher != nil {
		payload := rideRequestPayload{
			RideID:     ride.ID.String(),
			RideNumber: ride.RideNumber,
			PickupLocation: rideRequestLocation{
				Lat:     req.PickupLat,
				Lng:     req.PickupLng,
				Address: req.PickupAddress,
			},
			DestinationLocation: rideRequestLocation{
				Lat:     req.DestLat,
				Lng:     req.DestLng,
				Address: req.DestAddress,
			},
			RideType:                 req.VehicleType,
			EstimatedFare:            fare,
			EstimatedDurationMinutes: durationMin,
			MaxDistanceKm:            5,
			TimeoutSeconds:           30,
			CorrelationID:            uuid.New().String(),
		}
		body, mErr := json.Marshal(payload)
		if mErr != nil {
			log.Printf("Warning: failed to marshal ride request payload: %v", mErr)
		} else if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
			Exchange: "ride_topic",
			RouteKey: fmt.Sprintf("ride.request.%s", req.VehicleType),
			Message: amqp091.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		}); pubErr != nil {
			log.Printf("Warning: failed to publish ride request event: %v", pubErr)
		}
	}

	// Start timeout goroutine
	go func(rideID uuid.UUID) {
		// wait for 2 minutes
		t := time.NewTimer(2 * time.Minute)
		defer t.Stop()
		select {
		case <-t.C:
			// after timeout, check ride status
			ctx2 := context.Background()
			r, err := s.rideRepo.GetByID(ctx2, rideID)
			if err != nil {
				fmt.Printf("Warning: timeout check failed to get ride %s: %v\n", rideID.String(), err)
				return
			}
			if r.Status != nil && *r.Status == "REQUESTED" {
				reason := "NO_DRIVERS_AVAILABLE"
				cancelledRide, cerr := s.rideRepo.Cancel(ctx2, rideID, reason)
				if cerr != nil {
					fmt.Printf("Warning: failed to cancel ride %s after timeout: %v\n", rideID.String(), cerr)
					return
				}
				// record cancellation event
				eventData := []byte(fmt.Sprintf(`{"status":"CANCELLED","reason":"%s"}`, reason))
				_ = s.rideEventRepo.Create(ctx2, repository.CreateRideEventParams{
					RideID:    rideID,
					EventType: core.RideEventCancelled.String(),
					EventData: eventData,
				})
				// publish cancelled status
				if s.publisher != nil {
					cancelledMsg := map[string]interface{}{
						"ride_id":      cancelledRide.ID.String(),
						"ride_number":  cancelledRide.RideNumber,
						"passenger_id": cancelledRide.PassengerID.String(),
						"status":       "CANCELLED",
						"reason":       reason,
						"cancelled_at": time.Now().UTC(),
					}
					if pubErr := s.publisher.PublishRideStatus(ctx2, "CANCELLED", cancelledMsg); pubErr != nil {
						fmt.Printf("Warning: failed to publish ride cancelled event after timeout: %v\n", pubErr)
					}
				}
			}
		case <-ctx.Done():
			// request context cancelled; stop timer
			return
		}
	}(ride.ID)

	return CreateRideResponse{
		RideID:                   ride.ID.String(),
		RideNumber:               ride.RideNumber,
		Status:                   *ride.Status,
		EstimatedFare:            fare,
		EstimatedDurationMinutes: durationMin,
		EstimatedDistanceKm:      distanceKm,
	}, nil
}

func (s *RideService) generateRideNumber(date time.Time, counter int) string {
	datePart := date.Format("20060102")
	seq := fmt.Sprintf("%03d", counter)
	return fmt.Sprintf("RIDE_%s_%s", datePart, seq)
}

func (s *RideService) CancelRide(ctx context.Context, rideID uuid.UUID, passengerID uuid.UUID, reason string) (CancelRideResponse, error) {
	// First, validate that the ride exists and belongs to the passenger
	ride, err := s.rideRepo.GetByID(ctx, rideID)
	if err != nil {
		return CancelRideResponse{}, fmt.Errorf("ride not found: %w", err)
	}

	// Check if the ride belongs to the passenger
	if ride.PassengerID != passengerID {
		return CancelRideResponse{}, fmt.Errorf("unauthorized: ride does not belong to passenger")
	}

	// Check if ride is already cancelled or completed
	if ride.Status != nil {
		if *ride.Status == "CANCELLED" {
			return CancelRideResponse{}, fmt.Errorf("ride is already cancelled")
		}
		if *ride.Status == "COMPLETED" {
			return CancelRideResponse{}, fmt.Errorf("cannot cancel completed ride")
		}
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return CancelRideResponse{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	rideRepo := tx.RideRepository()
	eventRepo := tx.RideEventRepository()
	
	// Update ride status to CANCELLED using repository
	cancelledRide, err := rideRepo.Cancel(ctx, rideID, reason)
	if err != nil {
		return CancelRideResponse{}, fmt.Errorf("failed to cancel ride: %w", err)
	}

	// Record cancellation event
	eventData := []byte(fmt.Sprintf(`{"status":"CANCELLED","reason":"%s"}`, reason))
	err = eventRepo.Create(ctx, repository.CreateRideEventParams{
		RideID:    rideID,
		EventType: core.RideEventCancelled.String(),
		EventData: eventData,
	})
	if err != nil {
		return CancelRideResponse{}, fmt.Errorf("failed to create ride event: %w", err)
	}

	// If ride had a driver, return driver to AVAILABLE status
	if ride.DriverID != nil && !ride.DriverID.IsZero() {
		// Use legacy queries for driver status update - will be refactored later
		err = s.queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusAvailable.String(),
			ID:     *ride.DriverID,
		})
		if err != nil {
			// Log warning but don't fail the cancellation
			log.Printf("Warning: failed to update driver status after cancellation: %v", err)
		}
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return CancelRideResponse{}, err
	}

	// Publish ride cancelled event to RabbitMQ
	if s.publisher != nil {
		cancelledMsg := map[string]interface{}{
			"ride_id":      rideID.String(),
			"ride_number":  cancelledRide.RideNumber,
			"passenger_id": passengerID.String(),
			"status":       "CANCELLED",
			"reason":       reason,
			"cancelled_at": time.Now().UTC(),
			"previous_status": func() string {
				if ride.Status != nil {
					return *ride.Status
				}
				return ""
			}(),
		}
		body, mErr := json.Marshal(cancelledMsg)
		if mErr != nil {
			log.Printf("Warning: failed to marshal ride cancelled payload: %v", mErr)
		} else if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
			Exchange: "ride_topic",
			RouteKey: "ride.status.CANCELLED",
			Message: amqp091.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		}); pubErr != nil {
			log.Printf("Warning: failed to publish ride cancelled event: %v", pubErr)
		}
	}

	var cancelledAt time.Time
	if cancelledRide.CancelledAt != nil {
		cancelledAt = *cancelledRide.CancelledAt
	} else {
		cancelledAt = time.Now().UTC()
	}

	return CancelRideResponse{
		RideID:      rideID,
		Status:      "CANCELLED",
		CancelledAt: cancelledAt,
		Message:     "Ride cancelled successfully",
	}, nil
}

// UpdateRideStatusValidated updates ride status with state machine validation
func (s *RideService) UpdateRideStatusValidated(ctx context.Context, rideID uuid.UUID, newStatus core.RideStatus) error {
	// Get current ride state
	ride, err := s.rideRepo.GetByID(ctx, rideID)
	if err != nil {
		return fmt.Errorf("failed to get ride: %w", err)
	}

	// Parse current status
	var currentStatus core.RideStatus
	if ride.Status != nil {
		currentStatus, err = ParseRideStatus(*ride.Status)
		if err != nil {
			return fmt.Errorf("invalid current status: %w", err)
		}
	} else {
		return fmt.Errorf("ride has no status")
	}

	// Validate transition with driver check
	if err := s.stateMachine.ValidateTransitionWithDriver(currentStatus, newStatus, ride.DriverID); err != nil {
		return err
	}

	// Perform the update
	newStatusStr := newStatus.String()
	return s.rideRepo.UpdateStatus(ctx, rideID, newStatusStr)
}

// UpdateRideDriverValidated updates ride driver and status with state machine validation
func (s *RideService) UpdateRideDriverValidated(ctx context.Context, rideID uuid.UUID, driverID uuid.UUID, newStatus core.RideStatus) error {
	// Get current ride state
	ride, err := s.rideRepo.GetByID(ctx, rideID)
	if err != nil {
		return fmt.Errorf("failed to get ride: %w", err)
	}

	// Parse current status
	var currentStatus core.RideStatus
	if ride.Status != nil {
		currentStatus, err = ParseRideStatus(*ride.Status)
		if err != nil {
			return fmt.Errorf("invalid current status: %w", err)
		}
	} else {
		return fmt.Errorf("ride has no status")
	}

	// Validate transition with driver check
	if err := s.stateMachine.ValidateTransitionWithDriver(currentStatus, newStatus, &driverID); err != nil {
		return err
	}

	// Perform the update
	newStatusStr := newStatus.String()
	return s.rideRepo.UpdateDriver(ctx, rideID, driverID, newStatusStr)
}
