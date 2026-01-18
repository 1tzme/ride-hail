package events

import (
	"encoding/json"
	"time"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

// ///////////////////////////////////////////////////////////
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

// ///////////////////////////////////////////////////////////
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

// ///////////////////////////////////////////////////////////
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

func marshalPayload(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		return []byte{}
	}
	return data
}
