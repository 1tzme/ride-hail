package specification

import (
	"time"

	"ride-hail/internal/services/driver"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/geo"
)

type DriverIsAvailableSpec struct{}

func (s *DriverIsAvailableSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.Status == core.DriverStatusAvailable
}

type DriverIsVerifiedSpec struct{}

func (s *DriverIsVerifiedSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.IsVerified
}

type DriverHasMinimumRatingSpec struct {
	MinRating float64
}

func NewDriverHasMinimumRatingSpec(minRating float64) *DriverHasMinimumRatingSpec {
	return &DriverHasMinimumRatingSpec{
		MinRating: minRating,
	}
}

func (s *DriverHasMinimumRatingSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.Rating >= s.MinRating
}

type DriverHasVehicleTypeSpec struct {
	VehicleType string
}

func NewDriverHasVehicleTypeSpec(vehicleType string) *DriverHasVehicleTypeSpec {
	return &DriverHasVehicleTypeSpec{
		VehicleType: vehicleType,
	}
}

func (s *DriverHasVehicleTypeSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.VehicleType == s.VehicleType
}

type DriverHasNoActiveRideSpec struct{}

func (s *DriverHasNoActiveRideSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.CurrentRideID == nil
}

type DriverHasLocationSpec struct{}

func (s *DriverHasLocationSpec) IsSatisfiedBy(d driver.Driver) bool {
	return d.Location != nil
}

type DriverIsNearbySpec struct {
	PickupLat     float64
	PickupLng     float64
	MaxDistanceKm float64
}

func NewDriverIsNearbySpec(pickupLat, pickupLng, maxDistanceKm float64) *DriverIsNearbySpec {
	return &DriverIsNearbySpec{
		PickupLat:     pickupLat,
		PickupLng:     pickupLng,
		MaxDistanceKm: maxDistanceKm,
	}
}

func (s *DriverIsNearbySpec) IsSatisfiedBy(d driver.Driver) bool {
	if d.Location == nil {
		return false
	}

	distance := geo.Distance(
		s.PickupLat, s.PickupLng,
		d.Location.Latitude, d.Location.Longitude,
	)

	return distance <= s.MaxDistanceKm
}

type DriverLocationIsRecentSpec struct {
	MaxAge time.Duration
}

func NewDriverLocationIsRecentSpec(maxAge time.Duration) *DriverLocationIsRecentSpec {
	return &DriverLocationIsRecentSpec{
		MaxAge: maxAge,
	}
}

func (s *DriverLocationIsRecentSpec) IsSatisfiedBy(d driver.Driver) bool {
	if d.Location == nil {
		return false
	}
	age := time.Since(d.Location.UpdatedAt)

	return age <= s.MaxAge
}

type DriverCanAcceptRideSpec struct {
	RideRequest driver.RideRequest
}

func NewDriverCanAcceptRideSpec(request driver.RideRequest) *DriverCanAcceptRideSpec {
	return &DriverCanAcceptRideSpec{
		RideRequest: request,
	}
}

func (s *DriverCanAcceptRideSpec) IsSatisfiedBy(d driver.Driver) bool {
	if !(&DriverIsAvailableSpec{}).IsSatisfiedBy(d) {
		return false
	}

	if !(&DriverIsVerifiedSpec{}).IsSatisfiedBy(d) {
		return false
	}

	if !(&DriverHasNoActiveRideSpec{}).IsSatisfiedBy(d) {
		return false
	}

	if !NewDriverHasVehicleTypeSpec(s.RideRequest.VehicleType).IsSatisfiedBy(d) {
		return false
	}

	if !(&DriverHasLocationSpec{}).IsSatisfiedBy(d) {
		return false
	}

	if !NewDriverIsNearbySpec(
		s.RideRequest.PickupLatitude,
		s.RideRequest.PickupLongitude,
		s.RideRequest.MaxDistanceKm,
	).IsSatisfiedBy(d) {
		return false
	}

	if s.RideRequest.RequiredRating > 0 {
		if !NewDriverHasMinimumRatingSpec(s.RideRequest.RequiredRating).IsSatisfiedBy(d) {
			return false
		}
	}

	return NewDriverLocationIsRecentSpec(5 * time.Minute).IsSatisfiedBy(d)
}

type DriverIsEligibleForMatchingSpec struct {
	VehicleType string
}

func NewDriverIsEligibleForMatchingSpec(vehicleType string) *DriverIsEligibleForMatchingSpec {
	return &DriverIsEligibleForMatchingSpec{VehicleType: vehicleType}
}

func (s *DriverIsEligibleForMatchingSpec) IsSatisfiedBy(d driver.Driver) bool {
	isAvailable := (&DriverIsAvailableSpec{}).IsSatisfiedBy(d)
	isVerified := (&DriverIsVerifiedSpec{}).IsSatisfiedBy(d)
	hasNoActiveRide := (&DriverHasNoActiveRideSpec{}).IsSatisfiedBy(d)
	hasCorrectVehicleType := NewDriverHasVehicleTypeSpec(s.VehicleType).IsSatisfiedBy(d)
	hasLocation := (&DriverHasLocationSpec{}).IsSatisfiedBy(d)

	return isAvailable && isVerified && hasNoActiveRide && hasCorrectVehicleType && hasLocation
}
