package specification

import "ride-hail/pkg/uuid"

type Specification[T any] interface {
	IsSatisfiedBy(candidate T) bool
}

type Driver struct {
	ID            uuid.UUID
	Status        string
	VehicleType   string
	IsVerified    bool
	Rating        float64
	TotalRides    int
	CurrentRideID *uuid.UUID
	Location      *Location
}

type Location struct {
	Latitude       float64
	Longitude      float64
	AccuracyMeters float64
	SpeedKmh       float64
	HeadingDegrees float64
	Timestamp      int64 
}

type RideRequest struct {
	RideID               uuid.UUID
	VehicleType          string
	PickupLatitude       float64
	PickupLongitude      float64
	MaxDistanceKm        float64
	RequiredRating       float64
	EstimatedDurationMin int
}

type LocationUpdate struct {
	DriverID       uuid.UUID
	Location       Location
	LastUpdateTime int64
	RideID         *uuid.UUID
}
