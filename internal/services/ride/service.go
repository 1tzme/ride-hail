package ride

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ride-hail/internal/services/ride/domain"
	"ride-hail/internal/services/ride/event"
	"ride-hail/internal/services/ride/repository"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

// RideService handles core ride business logic and orchestration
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
	stateMachine *domain.RideStateMachine
	fareCalc     *domain.FareCalculator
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
		stateMachine:   &domain.RideStateMachine{},
		fareCalc:       domain.NewFareCalculator(),
	}
}

func (r *RideService) NewRideEventConsumer() *event.RideEventConsumer {
	return event.NewRideEventConsumer(r.db, r.queries, r.consumer)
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

// Helper functions

// generateRideNumber creates a unique ride number based on date and counter
func (s *RideService) generateRideNumber(date time.Time, counter int) string {
	datePart := date.Format("20060102")
	seq := fmt.Sprintf("%03d", counter)
	return fmt.Sprintf("RIDE_%s_%s", datePart, seq)
}

// RideRate defines pricing structure
type RideRate struct {
	Base   float64
	PerKm  float64
	PerMin float64
}

// Rates contains default fare rates for each vehicle type
var Rates = map[string]RideRate{
	"ECONOMY": {500, 100, 50},
	"PREMIUM": {800, 120, 60},
	"XL":      {1000, 150, 75},
}

// calculateFare computes ride fare based on vehicle type, distance and duration
func (r *RideService) calculateFare(rideType string, km float64, minutes int) float64 {
	rate := Rates[rideType]
	return rate.Base +
		(km * rate.PerKm) +
		(float64(minutes) * rate.PerMin)
}

// Validation methods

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
		currentStatus, err = domain.ParseRideStatus(*ride.Status)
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
		currentStatus, err = domain.ParseRideStatus(*ride.Status)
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
