package events

import (
	"encoding/json"
	"time"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

func marshalPayload(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		return []byte{}
	}
	return data
}

type RideRequestedEvent struct {
	RideID              uuid.UUID       `json:"ride_id"`
	RideNumber          string          `json:"ride_number,omitempty"`
	PassengerID         uuid.UUID       `json:"passenger_id,omitempty"`
	PickupLocation      domain.Location `json:"pickup_location"`
	DestinationLocation domain.Location `json:"destination_location"`
	RideType            string          `json:"ride_type,omitempty"`
	EstimatedFare       float64         `json:"estimated_fare,omitempty"`
	MaxDistanceKm       float64         `json:"max_distance_km,omitempty"`
	TimeoutSeconds      int             `json:"timeout_seconds,omitempty"`
	CorrelationID       string          `json:"correlation_id,omitempty"`
	Timestamp           time.Time       `json:"timestamp"`
}

func (e RideRequestedEvent) Name() string {
	return core.RideEventRequested.String()
}

func (e RideRequestedEvent) Payload() []byte {
	return marshalPayload(e)
}

type DriverMatchedEvent struct {
	RideID        uuid.UUID `json:"ride_id"`
	DriverID      uuid.UUID `json:"driver_id"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}

func (e DriverMatchedEvent) Name() string {
	return core.RideEventMatched.String()
}

func (e DriverMatchedEvent) Payload() []byte {
	return marshalPayload(e)
}

type DriverArrivedEvent struct {
	RideID    uuid.UUID       `json:"ride_id"`
	DriverID  uuid.UUID       `json:"driver_id"`
	Location  domain.Location `json:"location"`
	Timestamp time.Time       `json:"timestamp"`
}

func (e DriverArrivedEvent) Name() string {
	return core.RideEventArrived.String()
}

func (e DriverArrivedEvent) Payload() []byte {
	return marshalPayload(e)
}

type RideStartedEvent struct {
	RideID    uuid.UUID `json:"ride_id"`
	DriverID  uuid.UUID `json:"driver_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e RideStartedEvent) Name() string {
	return core.RideEventStarted.String()
}

func (e RideStartedEvent) Payload() []byte {
	return marshalPayload(e)
}

type RideCompletedEvent struct {
	RideID    uuid.UUID `json:"ride_id"`
	DriverID  uuid.UUID `json:"driver_id"`
	FinalFare float64   `json:"final_fare,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func (e RideCompletedEvent) Name() string {
	return core.RideEventCompleted.String()
}

func (e RideCompletedEvent) Payload() []byte {
	return marshalPayload(e)
}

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

type RideStatusChangedEvent struct {
	RideID    uuid.UUID  `json:"ride_id"`
	OldStatus string     `json:"old_status"`
	NewStatus string     `json:"new_status"`
	DriverID  *uuid.UUID `json:"driver_id,omitempty"`
	Timestamp time.Time  `json:"timestamp"`
}

func (e RideStatusChangedEvent) Name() string {
	return core.RideEventStatusChanged.String()
}

func (e RideStatusChangedEvent) Payload() []byte {
	return marshalPayload(e)
}

type RideLocationUpdatedEvent struct {
	RideID    uuid.UUID       `json:"ride_id"`
	DriverID  uuid.UUID       `json:"driver_id"`
	Location  domain.Location `json:"location"`
	Timestamp time.Time       `json:"timestamp"`
}

func (e RideLocationUpdatedEvent) Name() string {
	return core.RideEventLocationUpdated.String()
}

func (e RideLocationUpdatedEvent) Payload() []byte {
	return marshalPayload(e)
}

type FareAdjustedEvent struct {
	RideID    uuid.UUID `json:"ride_id"`
	OldFare   float64   `json:"old_fare"`
	NewFare   float64   `json:"new_fare"`
	Reason    string    `json:"reason,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func (e FareAdjustedEvent) Name() string {
	return core.RideEventFareAdjusted.String()
}

func (e FareAdjustedEvent) Payload() []byte {
	return marshalPayload(e)
}
