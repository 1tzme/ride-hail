package specification

import (
	"context"
	"errors"

	"ride-hail/internal/services/driver/domain"
	appErrors "ride-hail/internal/shared/errors"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
)

var (
	ErrDriverAlreadyOnline  = appErrors.NewConflictError("driver already online")
	ErrDriverAlreadyOffline = appErrors.NewConflictError("driver already offline")
)

type DriverSpecification struct {
	queries *sqlc.Queries
}

func NewDriverSpecification(queries *sqlc.Queries) *DriverSpecification {
	return &DriverSpecification{
		queries: queries,
	}
}

func (s *DriverSpecification) Online(ctx context.Context, arg domain.OnlineRequest) (uuid.UUID, error) {

	if err := arg.Validate(); err != nil {
		return uuid.Nil, appErrors.NewInvalidInputError(err.Error())
	}

	session, err := s.queries.GetCurrentDriverSession(ctx, arg.DriverID)

	if err == nil {
		return session.ID, ErrDriverAlreadyOnline
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}

	return uuid.Nil, err
}

func (s *DriverSpecification) Offline(ctx context.Context, driverID uuid.UUID) error {
	if driverID.IsZero() {
		return appErrors.NewInvalidInputError("driver_id is required")
	}

	_, err := s.queries.GetCurrentDriverSession(ctx, driverID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDriverAlreadyOffline
	}

	if err != nil {
		return err
	}

	_, err = s.queries.GetActiveRideByDriver(ctx, driverID)
	if err == nil {
		return appErrors.NewConflictError("driver has an active ride")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	return err
}

func (s *DriverSpecification) UpdateLocation(ctx context.Context, arg domain.LocationUpdateRequest) error {
	if arg.DriverID.IsZero() {
		return appErrors.NewInvalidInputError("driver_id is required")
	}

	if err := arg.Validate(); err != nil {
		return appErrors.NewInvalidInputError(err.Error())
	}

	_, err := s.queries.GetCurrentDriverSession(ctx, arg.DriverID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDriverAlreadyOffline
	}
	if err != nil {
		return err
	}

	return nil
}

func (s *DriverSpecification) StartRide(ctx context.Context, arg domain.StartRideInput) error {

	return nil
}

func (s *DriverSpecification) CompleteRide(ctx context.Context, arg domain.CompleteRideInput) error {
	if arg.DriverID.IsZero() {
		return appErrors.NewInvalidInputError("driver_id is required")
	}
	if arg.RideID.IsZero() {
		return appErrors.NewInvalidInputError("ride_id is required")
	}
	if arg.FinalLatitude < -90 || arg.FinalLatitude > 90 {
		return appErrors.NewInvalidInputError("invalid final latitude")
	}
	if arg.FinalLongitude < -180 || arg.FinalLongitude > 180 {
		return appErrors.NewInvalidInputError("invalid final longitude")
	}
	if arg.ActualDistanceKm < 0 {
		return appErrors.NewInvalidInputError("actual_distance_km cannot be negative")
	}
	if arg.ActualDurationMinutes < 0 {
		return appErrors.NewInvalidInputError("actual_duration_minutes cannot be negative")
	}

	_, err := s.queries.GetCurrentDriverSession(ctx, arg.DriverID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDriverAlreadyOffline
	}
	if err != nil {
		return err
	}

	return nil
}
