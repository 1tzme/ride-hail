package ride

import (
	"time"

	"ride-hail/pkg/uuid"
)

// Request types for API layer
type CreateRideRequest struct {
	PassengerID   uuid.UUID
	PickupLat     float64
	PickupLng     float64
	PickupAddress string
	DestLat       float64
	DestLng       float64
	DestAddress   string
	VehicleType   string
}

func (r *CreateRideRequest) Validate() error {
	return nil // Validation handled in handler via httputil validators
}

type CancelRideRequest struct {
	Reason string
}

func (r *CancelRideRequest) Validate() error {
	return nil // Validation handled in handler via httputil validators
}

// Response types
type CreateRideResponse struct {
	RideID                   string  `json:"ride_id"`
	RideNumber               string  `json:"ride_number"`
	Status                   string  `json:"status"`
	EstimatedFare            float64 `json:"estimated_fare"`
	EstimatedDurationMinutes int     `json:"estimated_duration_minutes"`
	EstimatedDistanceKm      float64 `json:"estimated_distance_km"`
}

type CancelRideResponse struct {
	RideID      uuid.UUID `json:"ride_id"`
	Status      string    `json:"status"`
	CancelledAt time.Time `json:"cancelled_at"`
	Message     string    `json:"message"`
}
