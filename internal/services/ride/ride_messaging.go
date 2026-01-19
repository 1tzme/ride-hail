package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"ride-hail/internal/services/ride/repository"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/uuid"

	"github.com/rabbitmq/amqp091-go"
)

// Messaging payload types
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

// publishRideRequest publishes a ride request event to RabbitMQ
func (s *RideService) publishRideRequest(ctx context.Context, ride *repository.Ride, req CreateRideRequest, fare float64, durationMin int) {
	if s.publisher == nil {
		return
	}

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
		return
	}

	if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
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

// publishRideCancelled publishes a ride cancellation event to RabbitMQ
func (s *RideService) publishRideCancelled(ctx context.Context, rideID uuid.UUID, rideNumber string, passengerID uuid.UUID, reason string, previousStatus string) {
	if s.publisher == nil {
		return
	}

	cancelledMsg := map[string]interface{}{
		"ride_id":         rideID.String(),
		"ride_number":     rideNumber,
		"passenger_id":    passengerID.String(),
		"status":          "CANCELLED",
		"reason":          reason,
		"cancelled_at":    time.Now().UTC(),
		"previous_status": previousStatus,
	}

	body, mErr := json.Marshal(cancelledMsg)
	if mErr != nil {
		log.Printf("Warning: failed to marshal ride cancelled payload: %v", mErr)
		return
	}

	if pubErr := s.publisher.Publish(ctx, mq.PublishArgs{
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

// publishTimeoutCancellation publishes cancellation due to timeout
func (s *RideService) publishTimeoutCancellation(ctx context.Context, ride *repository.Ride, reason string) {
	if s.publisher == nil {
		return
	}

	cancelledMsg := map[string]interface{}{
		"ride_id":      ride.ID.String(),
		"ride_number":  ride.RideNumber,
		"passenger_id": ride.PassengerID.String(),
		"status":       "CANCELLED",
		"reason":       reason,
		"cancelled_at": time.Now().UTC(),
	}

	if pubErr := s.publisher.PublishRideStatus(ctx, "CANCELLED", cancelledMsg); pubErr != nil {
		fmt.Printf("Warning: failed to publish ride cancelled event after timeout: %v\n", pubErr)
	}
}

// handleRideTimeout checks and cancels timed-out ride
func (s *RideService) handleRideTimeout(ctx context.Context, rideID uuid.UUID) {
	// wait for 2 minutes
	t := time.NewTimer(2 * time.Minute)
	defer t.Stop()

	select {
	case <-t.C:
		// after timeout, check ride status
		ctx2 := context.Background()
		ride, err := s.rideRepo.GetByID(ctx2, rideID)
		if err != nil {
			fmt.Printf("Warning: timeout check failed to get ride %s: %v\n", rideID.String(), err)
			return
		}

		if ride.Status != nil && *ride.Status == "REQUESTED" {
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
			s.publishTimeoutCancellation(ctx2, cancelledRide, reason)
		}
	case <-ctx.Done():
		// request context cancelled; stop timer
		return
	}
}
