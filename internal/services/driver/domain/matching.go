package domain

import (
	"time"

	"ride-hail/internal/shared/events"
	"ride-hail/pkg/uuid"
)

type WsEnvelope struct {
	Type string `json:"type"`
}

type DriverResponse struct {
	Type     string    `json:"type"`
	RideID   uuid.UUID `json:"ride_id"`
	Accepted bool      `json:"accepted"`
}

type AuthMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

type RideOffer struct {
	events.RideRequestedEvent
	DistanceToPickupKm float64   `json:"distance_to_pickup_km"`
	ExpiresAt          time.Time `json:"expires_at"`
}

func NewRideOffer(event events.RideRequestedEvent, distanceToPickupKm float64) RideOffer {
	expiresAt := time.Now().UTC().Add(time.Duration(event.TimeoutSeconds) * time.Second)
	return RideOffer{
		RideRequestedEvent: event,
		DistanceToPickupKm: distanceToPickupKm,
		ExpiresAt:          expiresAt,
	}
}
