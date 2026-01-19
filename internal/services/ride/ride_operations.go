package ride

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"ride-hail/internal/services/ride/repository"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/geo"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
)

// CreateRide creates a new ride request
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
	s.publishRideRequest(ctx, ride, req, fare, durationMin)

	// Start timeout goroutine
	go s.handleRideTimeout(ctx, ride.ID)

	return CreateRideResponse{
		RideID:                   ride.ID.String(),
		RideNumber:               ride.RideNumber,
		Status:                   *ride.Status,
		EstimatedFare:            fare,
		EstimatedDurationMinutes: durationMin,
		EstimatedDistanceKm:      distanceKm,
	}, nil
}

// CancelRide cancels an existing ride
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
	previousStatus := ""
	if ride.Status != nil {
		previousStatus = *ride.Status
	}
	s.publishRideCancelled(ctx, rideID, cancelledRide.RideNumber, passengerID, reason, previousStatus)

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
