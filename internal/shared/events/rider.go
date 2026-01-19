package events

import (
	"time"

	"ride-hail/internal/shared/core"
	sharedmodels "ride-hail/internal/shared/shared_models"
	"ride-hail/pkg/uuid"
)

type RideRequestedEvent struct {
	RideID              uuid.UUID             `json:"ride_id"`
	RideNumber          string                `json:"ride_number,omitempty"`
	PassengerID         uuid.UUID             `json:"passenger_id,omitempty"`
	PickupLocation      sharedmodels.Location `json:"pickup_location"`
	DestinationLocation sharedmodels.Location `json:"destination_location"`
	VehicleType         core.VehicleType      `json:"ride_type,omitempty"`
	EstimatedFare       float64               `json:"estimated_fare,omitempty"`
	MaxDistanceKm       float64               `json:"max_distance_km,omitempty"`
	TimeoutSeconds      int                   `json:"timeout_seconds,omitempty"`
	CorrelationID       string                `json:"correlation_id,omitempty"`
	Timestamp           time.Time             `json:"timestamp"`
}

func (e RideRequestedEvent) Name() string {
	return core.RideEventRequested.String()
}

func (e RideRequestedEvent) Payload() []byte {
	return marshalPayload(e)
}

// /////////////////////////////////////////////////////////
type RideCancelledEvent struct {
	RideID             uuid.UUID `json:"ride_id"`
	CancellationReason string    `json:"cancellation_reason,omitempty"`
	Timestamp          time.Time `json:"timestamp"`
}

func (e RideCancelledEvent) Name() string {
	return core.RideEventCancelled.String()
}

func (e RideCancelledEvent) Payload() []byte {
	return marshalPayload(e)
}
