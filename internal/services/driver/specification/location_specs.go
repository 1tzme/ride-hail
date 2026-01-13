package specification

import (
	"time"

	"ride-hail/pkg/geo"
)

type LocationIsValidSpec struct{}

func (s *LocationIsValidSpec) IsSatisfiedBy(location Location) bool {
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

func (s *LocationHasValidAccuracySpec) IsSatisfiedBy(location Location) bool {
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

func (s *LocationSpeedIsValidSpec) IsSatisfiedBy(location Location) bool {
	if location.SpeedKmh < 0 {
		return false
	}
	return location.SpeedKmh <= s.MaxSpeedKmh
}

type LocationHeadingIsValidSpec struct{}

func (s *LocationHeadingIsValidSpec) IsSatisfiedBy(location Location) bool {
	return location.HeadingDegrees >= 0 && location.HeadingDegrees <= 360
}

type LocationIsRecentSpec struct {
	MaxAgeSeconds int64
}

func NewLocationIsRecentSpec(maxAgeSeconds int64) *LocationIsRecentSpec {
	return &LocationIsRecentSpec{MaxAgeSeconds: maxAgeSeconds}
}

func (s *LocationIsRecentSpec) IsSatisfiedBy(location Location) bool {
	now := time.Now().Unix()
	age := now - location.Timestamp
	return age >= 0 && age <= s.MaxAgeSeconds
}

type LocationUpdateRateLimitSpec struct {
	MinIntervalSeconds int64
}

func NewLocationUpdateRateLimitSpec(minIntervalSeconds int64) *LocationUpdateRateLimitSpec {
	return &LocationUpdateRateLimitSpec{
		MinIntervalSeconds: minIntervalSeconds,
	}
}

func (s *LocationUpdateRateLimitSpec) IsSatisfiedBy(update LocationUpdate) bool {
	if update.LastUpdateTime == 0 {
		return true
	}

	now := time.Now().Unix()
	timeSinceLastUpdate := now - update.LastUpdateTime

	return timeSinceLastUpdate >= s.MinIntervalSeconds
}

type LocationUpdateHasValidDataSpec struct{}

func (s *LocationUpdateHasValidDataSpec) IsSatisfiedBy(update LocationUpdate) bool {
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

	if !NewLocationIsRecentSpec(10).IsSatisfiedBy(update.Location) {
		return false
	}

	return true
}

type LocationCanBeAcceptedSpec struct{}

func (s *LocationCanBeAcceptedSpec) IsSatisfiedBy(update LocationUpdate) bool {
	if !(&LocationUpdateHasValidDataSpec{}).IsSatisfiedBy(update) {
		return false
	}

	if !NewLocationUpdateRateLimitSpec(3).IsSatisfiedBy(update) {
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

func (s *LocationIsWithinServiceAreaSpec) IsSatisfiedBy(location Location) bool {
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
	PreviousLocation *Location
	MaxSpeedKmh      float64
}

func NewLocationMovementIsReasonableSpec(prevLocation *Location, maxSpeedKmh float64) *LocationMovementIsReasonableSpec {
	return &LocationMovementIsReasonableSpec{
		PreviousLocation: prevLocation,
		MaxSpeedKmh:      maxSpeedKmh,
	}
}

func (s *LocationMovementIsReasonableSpec) IsSatisfiedBy(update LocationUpdate) bool {
	if s.PreviousLocation == nil {
		return true
	}

	distance := geo.Distance(
		s.PreviousLocation.Latitude, s.PreviousLocation.Longitude,
		update.Location.Latitude, update.Location.Longitude,
	)

	timeDiff := float64(update.Location.Timestamp - s.PreviousLocation.Timestamp)
	if timeDiff <= 0 {
		return false
	}

	speedKmh := (distance / timeDiff) * 3600

	return speedKmh <= s.MaxSpeedKmh
}
