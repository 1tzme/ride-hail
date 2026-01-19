package models

import (
	"fmt"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

// POST /rides
type CreateRideRequest struct {
	PassengerID   uuid.UUID        `json:"passenger_id,omitempty"` // Set from JWT context, not request body
	PickupLat     float64          `json:"pickup_latitude"`
	PickupLng     float64          `json:"pickup_longitude"`
	PickupAddress string           `json:"pickup_address"`
	DestLat       float64          `json:"destination_latitude"`
	DestLng       float64          `json:"destination_longitude"`
	DestAddress   string           `json:"destination_address"`
	VehicleType   core.VehicleType `json:"ride_type"`
	MaxDistanceKm float64          `json:"max_km,omitempty"`
}

func (r *CreateRideRequest) Validate() error {

	if r.PickupLat < -90 || r.PickupLat > 90 {
		return fmt.Errorf("pickup_latitude must be between -90 and 90")
	}
	if r.PickupLng < -180 || r.PickupLng > 180 {
		return fmt.Errorf("pickup_longitude must be between -180 and 180")
	}
	if r.DestLat < -90 || r.DestLat > 90 {
		return fmt.Errorf("destination_latitude must be between -90 and 90")
	}
	if r.DestLng < -180 || r.DestLng > 180 {
		return fmt.Errorf("destination_longitude must be between -180 and 180")
	}

	if r.PickupAddress == "" {
		return fmt.Errorf("pickup_address is required")
	}
	if r.DestAddress == "" {
		return fmt.Errorf("destination_address is required")
	}

	if r.PickupLat == r.DestLat && r.PickupLng == r.DestLng {
		return fmt.Errorf("pickup and destination must be different")
	}

	return nil
}

type CreateRideResponse struct {
	RideID                   string  `json:"ride_id"`
	RideNumber               string  `json:"ride_number"`
	Status                   string  `json:"status"`
	EstimatedFare            float64 `json:"estimated_fare"`
	EstimatedDurationMinutes int     `json:"estimated_duration_minutes"`
	EstimatedDistanceKm      float64 `json:"estimated_distance_km"`
}

// POST /rides/{id}/cancel
type CancelRideRequest struct {
	Reason string `json:"reason"`
}

func (r *CancelRideRequest) Validate() error {
	if r.Reason == "" {
		return fmt.Errorf("cancellation reason is required")
	}
	if len(r.Reason) > 500 {
		return fmt.Errorf("reason too long (max 500 characters)")
	}
	return nil
}

type CancelRideResponse struct {
	RideID string `json:"ride_id"`
	Status string `json:"status"`
}
