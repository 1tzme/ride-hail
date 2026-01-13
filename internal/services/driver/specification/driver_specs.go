package specification

import (
	"time"

	"ride-hail/pkg/geo"
)

type DriverIsAvailableSpec struct {
	CompositeSpecification[Driver]
}

func NewDriverIsAvailableSpec() *DriverIsAvailableSpec {
	return &DriverIsAvailableSpec{}
}

func (s *DriverIsAvailableSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.Status == "AVAILABLE"
}

type DriverIsVerifiedSpec struct {
	CompositeSpecification[Driver]
}

func NewDriverIsVerifiedSpec() *DriverIsVerifiedSpec {
	return &DriverIsVerifiedSpec{}
}

func (s *DriverIsVerifiedSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.IsVerified
}

type DriverHasMinimumRatingSpec struct {
	CompositeSpecification[Driver]
	MinRating float64
}

func NewDriverHasMinimumRatingSpec(minRating float64) *DriverHasMinimumRatingSpec {
	return &DriverHasMinimumRatingSpec{
		MinRating: minRating,
	}
}

func (s *DriverHasMinimumRatingSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.Rating >= s.MinRating
}

type DriverHasVehicleTypeSpec struct {
	CompositeSpecification[Driver]
	VehicleType string
}

func NewDriverHasVehicleTypeSpec(vehicleType string) *DriverHasVehicleTypeSpec {
	return &DriverHasVehicleTypeSpec{
		VehicleType: vehicleType,
	}
}

func (s *DriverHasVehicleTypeSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.VehicleType == s.VehicleType
}

type DriverHasNoActiveRideSpec struct {
	CompositeSpecification[Driver]
}

func NewDriverHasNoActiveRideSpec() *DriverHasNoActiveRideSpec {
	return &DriverHasNoActiveRideSpec{}
}

func (s *DriverHasNoActiveRideSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.CurrentRideID == nil
}

type DriverHasLocationSpec struct {
	CompositeSpecification[Driver]
}

func NewDriverHasLocationSpec() *DriverHasLocationSpec {
	return &DriverHasLocationSpec{}
}

func (s *DriverHasLocationSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.Location != nil
}

type DriverIsNearbySpec struct {
	CompositeSpecification[Driver]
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

func (s *DriverIsNearbySpec) IsSatisfiedBy(driver Driver) bool {
	if driver.Location == nil {
		return false
	}

	distance := geo.Distance(
		s.PickupLat, s.PickupLng,
		driver.Location.Latitude, driver.Location.Longitude,
	)

	return distance <= s.MaxDistanceKm
}

type DriverLocationIsRecentSpec struct {
	CompositeSpecification[Driver]
	MaxAgeSeconds int64
}

func NewDriverLocationIsRecentSpec(maxAgeSeconds int64) *DriverLocationIsRecentSpec {
	return &DriverLocationIsRecentSpec{
		MaxAgeSeconds: maxAgeSeconds,
	}
}

func (s *DriverLocationIsRecentSpec) IsSatisfiedBy(driver Driver) bool {
	if driver.Location == nil {
		return false
	}

	now := time.Now().Unix()
	age := now - driver.Location.Timestamp

	return age <= s.MaxAgeSeconds
}

type DriverCanAcceptRideSpec struct {
	CompositeSpecification[Driver]
	RideRequest RideRequest
}

func NewDriverCanAcceptRideSpec(request RideRequest) *DriverCanAcceptRideSpec {
	return &DriverCanAcceptRideSpec{
		RideRequest: request,
	}
}

func (s *DriverCanAcceptRideSpec) IsSatisfiedBy(driver Driver) bool {
	isAvailable := NewDriverIsAvailableSpec().IsSatisfiedBy(driver)
	isVerified := NewDriverIsVerifiedSpec().IsSatisfiedBy(driver)
	hasNoActiveRide := NewDriverHasNoActiveRideSpec().IsSatisfiedBy(driver)
	hasCorrectVehicleType := NewDriverHasVehicleTypeSpec(s.RideRequest.VehicleType).IsSatisfiedBy(driver)
	hasLocation := NewDriverHasLocationSpec().IsSatisfiedBy(driver)

	if !isAvailable || !isVerified || !hasNoActiveRide || !hasCorrectVehicleType || !hasLocation {
		return false
	}

	isNearby := NewDriverIsNearbySpec(
		s.RideRequest.PickupLatitude,
		s.RideRequest.PickupLongitude,
		s.RideRequest.MaxDistanceKm,
	).IsSatisfiedBy(driver)

	if !isNearby {
		return false
	}

	if s.RideRequest.RequiredRating > 0 {
		hasMinRating := NewDriverHasMinimumRatingSpec(s.RideRequest.RequiredRating).IsSatisfiedBy(driver)
		if !hasMinRating {
			return false
		}
	}

	locationIsRecent := NewDriverLocationIsRecentSpec(300).IsSatisfiedBy(driver)

	return locationIsRecent
}

// водитель подходит для matching алгоритма (используется при поиске водителей для конкретной поездки)
type DriverIsEligibleForMatchingSpec struct {
	CompositeSpecification[Driver]
	VehicleType string
}

func NewDriverIsEligibleForMatchingSpec(vehicleType string) *DriverIsEligibleForMatchingSpec {
	return &DriverIsEligibleForMatchingSpec{
		VehicleType: vehicleType,
	}
}

func (s *DriverIsEligibleForMatchingSpec) IsSatisfiedBy(driver Driver) bool {
	isAvailable := NewDriverIsAvailableSpec().IsSatisfiedBy(driver)
	isVerified := NewDriverIsVerifiedSpec().IsSatisfiedBy(driver)
	hasNoActiveRide := NewDriverHasNoActiveRideSpec().IsSatisfiedBy(driver)
	hasCorrectVehicleType := NewDriverHasVehicleTypeSpec(s.VehicleType).IsSatisfiedBy(driver)
	hasLocation := NewDriverHasLocationSpec().IsSatisfiedBy(driver)

	return isAvailable && isVerified && hasNoActiveRide && hasCorrectVehicleType && hasLocation
}
