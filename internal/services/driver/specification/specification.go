package specification

import "ride-hail/pkg/uuid"

// базовый интерфейс для всех спецификаций
type Specification[T any] interface {
	IsSatisfiedBy(candidate T) bool
}

type CompositeSpecification[T any] struct {
	Specification[T]
}

func (s *CompositeSpecification[T]) And(other Specification[T]) Specification[T] {
	return &AndSpecification[T]{left: s, right: other}
}

func (s *CompositeSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &OrSpecification[T]{left: s, right: other}
}

func (s *CompositeSpecification[T]) Not() Specification[T] {
	return &NotSpecification[T]{spec: s}
}

// логическое И
type AndSpecification[T any] struct {
	left  Specification[T]
	right Specification[T]
}

func (s *AndSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return s.left.IsSatisfiedBy(candidate) && s.right.IsSatisfiedBy(candidate)
}

func (s *AndSpecification[T]) And(other Specification[T]) Specification[T] {
	return &AndSpecification[T]{left: s, right: other}
}

func (s *AndSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &OrSpecification[T]{left: s, right: other}
}

func (s *AndSpecification[T]) Not() Specification[T] {
	return &NotSpecification[T]{spec: s}
}

// логическое ИЛИ
type OrSpecification[T any] struct {
	left  Specification[T]
	right Specification[T]
}

func (s *OrSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return s.left.IsSatisfiedBy(candidate) || s.right.IsSatisfiedBy(candidate)
}

func (s *OrSpecification[T]) And(other Specification[T]) Specification[T] {
	return &AndSpecification[T]{left: s, right: other}
}

func (s *OrSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &OrSpecification[T]{left: s, right: other}
}

func (s *OrSpecification[T]) Not() Specification[T] {
	return &NotSpecification[T]{spec: s}
}

// логическое НЕ
type NotSpecification[T any] struct {
	spec Specification[T]
}

func (s *NotSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return !s.spec.IsSatisfiedBy(candidate)
}

func (s *NotSpecification[T]) And(other Specification[T]) Specification[T] {
	return &AndSpecification[T]{left: s, right: other}
}

func (s *NotSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &OrSpecification[T]{left: s, right: other}
}

func (s *NotSpecification[T]) Not() Specification[T] {
	return &NotSpecification[T]{spec: s}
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
	Timestamp      int64 // Unix timestamp
}

type RideRequest struct {
	RideID              uuid.UUID
	VehicleType         string
	PickupLatitude      float64
	PickupLongitude     float64
	MaxDistanceKm       float64
	RequiredRating      float64
	EstimatedDurationMin int
}

type LocationUpdate struct {
	DriverID       uuid.UUID
	Location       Location
	LastUpdateTime int64
	RideID         *uuid.UUID
}