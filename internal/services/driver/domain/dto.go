package domain

import (
	"errors"
	"time"

	"ride-hail/internal/shared/validation"
	"ride-hail/pkg/uuid"
)

type RegisterDriverInput struct {
	UserID        uuid.UUID
	LicenseNumber string
	VehicleType   string
	VehicleAttrs  map[string]interface{}
}

func (r *RegisterDriverInput) Validate() error {
	if r.UserID.IsZero() {
		return errors.New("user_id is required")
	}
	if err := validation.ValidateRequired("license_number", r.LicenseNumber); err != nil {
		return err
	}
	if err := validation.ValidateRequired("vehicle_type", r.VehicleType); err != nil {
		return err
	}
	if err := validation.ValidateOneOf("vehicle_type", r.VehicleType, []string{"ECONOMY", "PREMIUM", "XL"}); err != nil {
		return err
	}
	return nil
}

type OnlineRequest struct {
	DriverID  uuid.UUID
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (r *OnlineRequest) Validate() error {
	return validation.ValidateCoordinates(r.Latitude, r.Longitude)
}

type LocationUpdateRequest struct {
	DriverID       uuid.UUID  `json:"-"`
	RideID         *uuid.UUID `json:"ride_id,omitempty"`
	Latitude       float64    `json:"latitude"`
	Longitude      float64    `json:"longitude"`
	AccuracyMeters float64    `json:"accuracy_meters"`
	SpeedKmh       float64    `json:"speed_kmh"`
	HeadingDegrees float64    `json:"heading_degrees"`
}

func (r *LocationUpdateRequest) Validate() error {
	if err := validation.ValidateCoordinates(r.Latitude, r.Longitude); err != nil {
		return err
	}
	if err := validation.ValidatePositive("accuracy_meters", r.AccuracyMeters); err != nil {
		return err
	}
	if err := validation.ValidatePositive("speed_kmh", r.SpeedKmh); err != nil {
		return err
	}
	if err := validation.ValidateRange("heading_degrees", r.HeadingDegrees, 0, 360); err != nil {
		return err
	}
	return nil
}

type StartRideRequest struct {
	DriverID  uuid.UUID `json:"-"` // Set from path, not request body
	RideID    string    `json:"ride_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
}

func (r *StartRideRequest) Validate() error {
	if err := validation.ValidateRequired("ride_id", r.RideID); err != nil {
		return err
	}
	return validation.ValidateCoordinates(r.Latitude, r.Longitude)
}

type CompleteRideRequest struct {
	DriverID              uuid.UUID `json:"-"` // Set from path, not request body
	RideID                uuid.UUID `json:"ride_id"`
	FinalLatitude         float64   `json:"final_location.latitude"`
	FinalLongitude        float64   `json:"final_location.longitude"`
	ActualDistanceKm      float64   `json:"actual_distance_km"`
	ActualDurationMinutes int       `json:"actual_duration_minutes"`
}

func (r *CompleteRideRequest) Validate() error {
	if r.RideID.IsZero() {
		return errors.New("ride_id is required")
	}
	if err := validation.ValidateCoordinates(r.FinalLatitude, r.FinalLongitude); err != nil {
		return err
	}
	if err := validation.ValidatePositive("actual_distance_km", r.ActualDistanceKm); err != nil {
		return err
	}
	if err := validation.ValidatePositiveInt("actual_duration_minutes", r.ActualDurationMinutes); err != nil {
		return err
	}
	return nil
}

type OnlineResponse struct {
	Status    string    `json:"status"`
	SessionID uuid.UUID `json:"session_id"`
	Message   string    `json:"message"`
}

type OfflineResponse struct {
	Status         string          `json:"status"`
	SessionID      uuid.UUID       `json:"session_id"`
	SessionSummary *SessionSummary `json:"session_summary,omitempty"`
	Message        string          `json:"message"`
}

type SessionSummary struct {
	DurationHours  float64 `json:"duration_hours"`
	RidesCompleted int     `json:"rides_completed"`
	Earnings       float64 `json:"earnings"`
}

type LocationUpdateResponse struct {
	CoordinateID string    `json:"coordinate_id"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type StartRideResponse struct {
	RideID    string    `json:"ride_id"`
	Status    string    `json:"status"`
	StartedAt time.Time `json:"started_at"`
	Message   string    `json:"message"`
}

type CompleteRideResponse struct {
	RideID         string    `json:"ride_id"`
	Status         string    `json:"status"`
	CompletedAt    time.Time `json:"completed_at"`
	DriverEarnings float64   `json:"driver_earnings"`
	Message        string    `json:"message"`
}

// Note: ErrorResponse removed - use internal/shared/errors.ErrorResponse instead
