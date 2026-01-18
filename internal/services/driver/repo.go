package driver

import (
	"context"
	"errors"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
)

func statusOnline(ctx context.Context, qtx sqlc.Querier, args domain.OnlineRequest) error {
	err := qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusAvailable.String(),
		ID:     args.DriverID,
	})

	return err
}

func statusOffline(ctx context.Context, qtx sqlc.Querier, driverID uuid.UUID) error {
	err := qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusOffline.String(),
		ID:     driverID,
	})

	return err
}

func createSession(ctx context.Context, qtx sqlc.Querier, driverID uuid.UUID) (uuid.UUID, error) {
	session, err := qtx.CreateDriverSession(ctx, driverID)
	if err != nil {
		return uuid.Nil, err
	}

	return session.ID, nil
}

func createCoordinatesRecord(ctx context.Context, qtx sqlc.Querier, args domain.LocationUpdateRequest) (id uuid.UUID, err error) {
	coordinate, err := qtx.CreateCoordinateForDriver(ctx, sqlc.CreateCoordinateForDriverParams{
		EntityID:  args.DriverID,
		Address:   "",
		Latitude:  sqlc.NumericFromFloat(args.Latitude),
		Longitude: sqlc.NumericFromFloat(args.Longitude),
	})
	if err != nil {
		return uuid.Nil, err
	}

	return coordinate.ID, nil
}

func moveLocationToHistory(ctx context.Context, qtx sqlc.Querier, args domain.LocationUpdateRequest) error {
	currLocation, err := qtx.GetDriverCurrentLocation(ctx, args.DriverID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	rideId := uuid.Nil
	if args.RideID != nil {
		rideId = *args.RideID
	}

	err = qtx.CreateLocationHistory(ctx, sqlc.CreateLocationHistoryParams{
		DriverID:       args.DriverID,
		Latitude:       currLocation.Latitude,
		Longitude:      currLocation.Longitude,
		AccuracyMeters: sqlc.NumericFromFloat(args.AccuracyMeters),
		SpeedKmh:       sqlc.NumericFromFloat(args.SpeedKmh),
		HeadingDegrees: sqlc.NumericFromFloat(args.HeadingDegrees),
		Rideid:         rideId,
	})

	return err
}

func UpdateDriverStatus(ctx context.Context, qtx sqlc.Querier, driverID uuid.UUID, status core.DriverStatus) error {
	err := qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: status.String(),
		ID:     driverID,
	})

	return err
}

func completeRide(ctx context.Context, qtx sqlc.Querier, rideID uuid.UUID, finalFare float64) error {
	return qtx.UpdateRideCompleted(ctx, sqlc.UpdateRideCompletedParams{
		ID:        rideID,
		FinalFare: sqlc.NumericFromFloat(finalFare),
	})
}

func updateDriverEarnings(ctx context.Context, qtx sqlc.Querier, driverID uuid.UUID, earnings float64) error {
	return qtx.UpdateDriverStats(ctx, sqlc.UpdateDriverStatsParams{
		ID:            driverID,
		TotalEarnings: sqlc.NumericFromFloat(earnings),
	})
}

func updateSessionEarnings(ctx context.Context, qtx sqlc.Querier, sessionID uuid.UUID, earnings float64) error {
	return qtx.UpdateSessionStats(ctx, sqlc.UpdateSessionStatsParams{
		ID:            sessionID,
		TotalEarnings: sqlc.NumericFromFloat(earnings),
	})
}
