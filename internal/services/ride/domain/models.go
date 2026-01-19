package domain

import (
	"time"

	"ride-hail/pkg/uuid"
)

// Ride represents a ride entity in the domain
type Ride struct {
	ID                       uuid.UUID
	RideNumber               string
	PassengerID              uuid.UUID
	DriverID                 *uuid.UUID
	Status                   *string
	VehicleType              *string
	EstimatedFare            float64
	ActualFare               *float64
	PickupCoordinateID       uuid.UUID
	DestinationCoordinateID  uuid.UUID
	EstimatedDistanceKm      float64
	EstimatedDurationMinutes *int
	RequestedAt              time.Time
	AcceptedAt               *time.Time
	StartedAt                *time.Time
	CompletedAt              *time.Time
	CancelledAt              *time.Time
	CancellationReason       *string
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// Coordinate represents a location coordinate
type Coordinate struct {
	ID        uuid.UUID
	EntityID  uuid.UUID
	Address   string
	Latitude  float64
	Longitude float64
	CreatedAt time.Time
}

// RideEvent represents a ride lifecycle event
type RideEvent struct {
	ID        uuid.UUID
	RideID    uuid.UUID
	EventType string
	EventData []byte
	CreatedAt time.Time
}
