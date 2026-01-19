package events

import (
	"time"

	"ride-hail/internal/shared/core"
	sharedmodels "ride-hail/internal/shared/shared_models"
	"ride-hail/pkg/uuid"
)

type DriverLocationUpdatedEvent struct {
	RideID    uuid.UUID             `json:"ride_id"`
	DriverID  uuid.UUID             `json:"driver_id"`
	Location  sharedmodels.Location `json:"location"`
	Timestamp time.Time             `json:"timestamp"`
}

func (e DriverLocationUpdatedEvent) Name() string {
	return core.RideEventLocationUpdated.String()
}

func (e DriverLocationUpdatedEvent) Payload() []byte {
	return marshalPayload(e)
}

// ///////////////////////////////////////////////////////////
type DriverMatchedEvent struct {
	RideID         uuid.UUID             `json:"ride_id"`
	DriverID       uuid.UUID             `json:"driver_id"`
	Status         core.DriverStatus     `json:"status"`
	DriverLocation sharedmodels.Location `json:"driver_location"`
	Timestamp      time.Time             `json:"timestamp"`
}

func (e DriverMatchedEvent) Name() string {
	return core.RideEventMatched.String()
}

func (e DriverMatchedEvent) Payload() []byte {
	return marshalPayload(e)
}

type DriverCancelledEvent struct {
	RideID    uuid.UUID `json:"ride_id"`
	DriverID  uuid.UUID `json:"driver_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e DriverCancelledEvent) Name() string {
	return "DRIVER_CANCELLED"
}

func (e DriverCancelledEvent) Payload() []byte {
	return marshalPayload(e)
}

// not event just a helper
type RideId struct {
	RideID uuid.UUID `json:"ride_id"`
}
