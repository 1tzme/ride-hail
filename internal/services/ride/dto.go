package ride

import (
	"fmt"
	"time"

	"ride-hail/internal/shared/types"
	"ride-hail/internal/shared/validation"
	"ride-hail/pkg/uuid"
)

// POST /rides
type CreateRideRequest struct {
	PassengerID   uuid.UUID `json:"passenger_id,omitempty"` // Set from JWT context, not request body
	PickupLat     float64   `json:"pickup_latitude"`
	PickupLng     float64   `json:"pickup_longitude"`
	PickupAddress string    `json:"pickup_address"`
	DestLat       float64   `json:"destination_latitude"`
	DestLng       float64   `json:"destination_longitude"`
	DestAddress   string    `json:"destination_address"`
	VehicleType   string    `json:"ride_type"`
}

func (r *CreateRideRequest) Validate() error {
	if err := validation.ValidateOneOf("vehicle_type", r.VehicleType, []string{"ECONOMY", "PREMIUM", "XL"}); err != nil {
		return err
	}

	if err := validation.ValidateCoordinates(r.PickupLat, r.PickupLng); err != nil {
		return fmt.Errorf("pickup: %w", err)
	}
	if err := validation.ValidateCoordinates(r.DestLat, r.DestLng); err != nil {
		return fmt.Errorf("destination: %w", err)
	}

	if err := validation.ValidateRequired("pickup_address", r.PickupAddress); err != nil {
		return err
	}
	if err := validation.ValidateRequired("destination_address", r.DestAddress); err != nil {
		return err
	}

	if r.PickupLat == r.DestLat && r.PickupLng == r.DestLng {
		return fmt.Errorf("pickup and destination must be different")
	}

	return nil
}

// POST /rides/{id}/cancel
type CancelRideRequest struct {
	Reason string `json:"reason"`
}

func (r *CancelRideRequest) Validate() error {
	if err := validation.ValidateRequired("reason", r.Reason); err != nil {
		return fmt.Errorf("cancellation %w", err)
	}
	if err := validation.ValidateMaxLength("reason", r.Reason, 500); err != nil {
		return err
	}
	return nil
}

type RideResponse struct {
	ID                string    `json:"id"`
	RideNumber        string    `json:"ride_number"`
	Status            string    `json:"status"`
	VehicleType       string    `json:"vehicle_type,omitempty"`
	EstimatedFare     float64   `json:"estimated_fare,omitempty"`
	EstimatedDuration int       `json:"estimated_duration_minutes,omitempty"`
	EstimatedDistance float64   `json:"estimated_distance_km,omitempty"`
	RequestedAt       time.Time `json:"requested_at"`
	PickupLocation types.Location `json:"pickup_location,omitempty"`
	DestLocation   types.Location `json:"destination_location,omitempty"`
}

// Location is an alias for the shared types.Location
type Location = types.Location

type CancelRideResponse struct {
	RideID      uuid.UUID `json:"ride_id"`
	Status      string    `json:"status"`
	CancelledAt time.Time `json:"cancelled_at"`
	Message     string    `json:"message"`
}

// Note: ErrorResponse removed - use internal/shared/errors.ErrorResponse instead

