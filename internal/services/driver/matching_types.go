package driver

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// WebSocket envelope
type wsEnvelope struct {
	Type string `json:"type"`
}

// Ride request from RabbitMQ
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

// Ride offer sent to driver via WebSocket
type rideOfferPayload struct {
	Type                     string            `json:"type"`
	OfferID                  string            `json:"offer_id"`
	RideID                   string            `json:"ride_id"`
	RideNumber               string            `json:"ride_number"`
	PickupLocation           rideOfferLocation `json:"pickup_location"`
	DestinationLocation      rideOfferLocation `json:"destination_location"`
	EstimatedFare            float64           `json:"estimated_fare"`
	DistanceToPickupKm       float64           `json:"distance_to_pickup_km"`
	EstimatedRideDurationMin int               `json:"estimated_ride_duration_minutes"`
	ExpiresAt                time.Time         `json:"expires_at"`
}

type rideOfferLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
}

// Driver response from WebSocket
type rideResponsePayload struct {
	Type     string `json:"type"`
	RideID   string `json:"ride_id"`
	Accepted bool   `json:"accepted"`
}

// Driver response published to RabbitMQ
type driverResponsePayload struct {
	RideID         string                 `json:"ride_id"`
	DriverID       string                 `json:"driver_id"`
	Accepted       bool                   `json:"accepted"`
	DriverLocation *driverLocationPayload `json:"driver_location,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

type driverLocationPayload struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Driver status change event
type driverStatusPayload struct {
	DriverID  string    `json:"driver_id"`
	Status    string    `json:"status"`
	RideID    string    `json:"ride_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// Helper function to convert pgtype.Numeric to float64
func NumericToFloat(n pgtype.Numeric) float64 {
	floatVal, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return floatVal.Float64
}
