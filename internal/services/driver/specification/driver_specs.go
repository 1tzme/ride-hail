package specification

import (
	"time"

	"ride-hail/pkg/geo"
)

type DriverIsAvailableSpec struct{}

func (s *DriverIsAvailableSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.Status == "AVAILABLE"
}

type DriverIsVerifiedSpec struct{}

func (s *DriverIsVerifiedSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.IsVerified
}

type DriverHasMinimumRatingSpec struct {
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

type DriverHasNoActiveRideSpec struct{}

func (s *DriverHasNoActiveRideSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.CurrentRideID == nil
}

type DriverHasLocationSpec struct{}

func (s *DriverHasLocationSpec) IsSatisfiedBy(driver Driver) bool {
	return driver.Location != nil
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
	RideRequest RideRequest
}

func NewDriverCanAcceptRideSpec(request RideRequest) *DriverCanAcceptRideSpec {
	return &DriverCanAcceptRideSpec{
		RideRequest: request,
	}
}

func (s *DriverCanAcceptRideSpec) IsSatisfiedBy(driver Driver) bool {
	if !(&DriverIsAvailableSpec{}).IsSatisfiedBy(driver) {
		return false
	}

	if !(&DriverIsVerifiedSpec{}).IsSatisfiedBy(driver) {
		return false
	}

	if !(&DriverHasNoActiveRideSpec{}).IsSatisfiedBy(driver) {
		return false
	}

	if !NewDriverHasVehicleTypeSpec(s.RideRequest.VehicleType).IsSatisfiedBy(driver) {
		return false
	}

	if !(&DriverHasLocationSpec{}).IsSatisfiedBy(driver) {
		return false
	}

	if !NewDriverIsNearbySpec(
		s.RideRequest.PickupLatitude,
		s.RideRequest.PickupLongitude,
		s.RideRequest.MaxDistanceKm,
	).IsSatisfiedBy(driver) {
		return false
	}

	if s.RideRequest.RequiredRating > 0 {
		if !NewDriverHasMinimumRatingSpec(s.RideRequest.RequiredRating).IsSatisfiedBy(driver) {
			return false
		}
	}

	return NewDriverLocationIsRecentSpec(300).IsSatisfiedBy(driver)
}
