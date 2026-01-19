package api

import (
	"time"

	"ride-hail/internal/shared/types"
)

// RideResponse represents a ride in API responses
type RideResponse struct {
	ID                string    `json:"id"`
	RideNumber        string    `json:"ride_number"`
	Status            string    `json:"status"`
	VehicleType       string    `json:"vehicle_type,omitempty"`
	EstimatedFare     float64   `json:"estimated_fare,omitempty"`
	EstimatedDuration int       `json:"estimated_duration_minutes,omitempty"`
	EstimatedDistance float64   `json:"estimated_distance_km,omitempty"`
	RequestedAt       time.Time `json:"requested_at"`
	PickupLocation    types.Location `json:"pickup_location,omitempty"`
	DestLocation      types.Location `json:"destination_location,omitempty"`
}

// Location is an alias for the shared types.Location
type Location = types.Location

