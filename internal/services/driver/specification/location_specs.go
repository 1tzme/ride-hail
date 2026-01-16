package specification

import (
	"time"

	"ride-hail/internal/services/driver"
	"ride-hail/pkg/geo"
)

type LocationIsValidSpec struct{}

func (s *LocationIsValidSpec) IsSatisfiedBy(location driver.Location) bool {
	if location.Latitude < -90 || location.Latitude > 90 {
		return false
	}

	if location.Longitude < -180 || location.Longitude > 180 {
		return false
	}

	return true
}

type LocationHasValidAccuracySpec struct {
	MaxAccuracyMeters float64
}

func NewLocationHasValidAccuracySpec(maxAccuracyMeters float64) *LocationHasValidAccuracySpec {
	return &LocationHasValidAccuracySpec{MaxAccuracyMeters: maxAccuracyMeters}
}

func (s *LocationHasValidAccuracySpec) IsSatisfiedBy(location driver.Location) bool {
	if location.AccuracyMeters < 0 {
		return false
	}
	return location.AccuracyMeters <= s.MaxAccuracyMeters
}

type LocationSpeedIsValidSpec struct {
	MaxSpeedKmh float64
}

func NewLocationSpeedIsValidSpec(maxSpeedKmh float64) *LocationSpeedIsValidSpec {
	return &LocationSpeedIsValidSpec{MaxSpeedKmh: maxSpeedKmh}
}

func (s *LocationSpeedIsValidSpec) IsSatisfiedBy(location driver.Location) bool {
	if location.SpeedKmh < 0 {
		return false
	}
	return location.SpeedKmh <= s.MaxSpeedKmh
}

type LocationHeadingIsValidSpec struct{}

func (s *LocationHeadingIsValidSpec) IsSatisfiedBy(location driver.Location) bool {
	return location.HeadingDegrees >= 0 && location.HeadingDegrees <= 360
}

type LocationIsRecentSpec struct {
	MaxAge time.Duration
}

func NewLocationIsRecentSpec(maxAge time.Duration) *LocationIsRecentSpec {
	return &LocationIsRecentSpec{MaxAge: maxAge}
}

func (s *LocationIsRecentSpec) IsSatisfiedBy(location driver.Location) bool {
	age := time.Since(location.UpdatedAt)
	return age >= 0 && age <= s.MaxAge
}

type LocationUpdateRateLimitSpec struct {
	MinInterval time.Duration
}

func NewLocationUpdateRateLimitSpec(minInterval time.Duration) *LocationUpdateRateLimitSpec {
	return &LocationUpdateRateLimitSpec{
		MinInterval: minInterval,
	}
}

func (s *LocationUpdateRateLimitSpec) IsSatisfiedBy(update driver.LocationUpdate) bool {
	if update.LastUpdateTime.IsZero() {
		return true
	}

	timeSinceLastUpdate := time.Since(update.LastUpdateTime)

	return timeSinceLastUpdate >= s.MinInterval
}

type LocationUpdateHasValidDataSpec struct{}

func (s *LocationUpdateHasValidDataSpec) IsSatisfiedBy(update driver.LocationUpdate) bool {
	location := update.Location

	if !(&LocationIsValidSpec{}).IsSatisfiedBy(location) {
		return false
	}

	if !NewLocationHasValidAccuracySpec(100).IsSatisfiedBy(update.Location) {
		return false
	}

	if !NewLocationSpeedIsValidSpec(150).IsSatisfiedBy(update.Location) {
		return false
	}

	if !(&LocationHeadingIsValidSpec{}).IsSatisfiedBy(update.Location) {
		return false
	}

	if !NewLocationIsRecentSpec(10 * time.Second).IsSatisfiedBy(update.Location) {
		return false
	}

	return true
}

type LocationCanBeAcceptedSpec struct{}

func (s *LocationCanBeAcceptedSpec) IsSatisfiedBy(update driver.LocationUpdate) bool {
	if !(&LocationUpdateHasValidDataSpec{}).IsSatisfiedBy(update) {
		return false
	}

	if !NewLocationUpdateRateLimitSpec(3 * time.Second).IsSatisfiedBy(update) {
		return false
	}

	return true
}

type LocationIsWithinServiceAreaSpec struct {
	CenterLat float64
	CenterLng float64
	RadiusKm  float64
}

func NewLocationIsWithinServiceAreaSpec(centerLat, centerLng, radiusKm float64) *LocationIsWithinServiceAreaSpec {
	return &LocationIsWithinServiceAreaSpec{
		CenterLat: centerLat,
		CenterLng: centerLng,
		RadiusKm:  radiusKm,
	}
}

func (s *LocationIsWithinServiceAreaSpec) IsSatisfiedBy(location driver.Location) bool {
	if !(&LocationIsValidSpec{}).IsSatisfiedBy(location) {
		return false
	}

	distance := geo.Distance(
		s.CenterLat, s.CenterLng,
		location.Latitude, location.Longitude,
	)

	return distance <= s.RadiusKm
}

// проверяет, что движение водителя реалистично (используется для защиты от GPS spoofing)
type LocationMovementIsReasonableSpec struct {
	PreviousLocation *driver.Location
	MaxSpeedKmh      float64
}

func NewLocationMovementIsReasonableSpec(prevLocation *driver.Location, maxSpeedKmh float64) *LocationMovementIsReasonableSpec {
	return &LocationMovementIsReasonableSpec{
		PreviousLocation: prevLocation,
		MaxSpeedKmh:      maxSpeedKmh,
	}
}

func (s *LocationMovementIsReasonableSpec) IsSatisfiedBy(update driver.LocationUpdate) bool {
	if s.PreviousLocation == nil {
		return true
	}

	distance := geo.Distance(
		s.PreviousLocation.Latitude, s.PreviousLocation.Longitude,
		update.Location.Latitude, update.Location.Longitude,
	)

	timeDiff := update.Location.UpdatedAt.Sub(s.PreviousLocation.UpdatedAt).Seconds()

	if timeDiff <= 0 {
		return false
	}

	speedKmh := (distance / timeDiff) * 3600

	return speedKmh <= s.MaxSpeedKmh
}
