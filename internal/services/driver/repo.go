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
func createCoordinatesRecord(ctx context.Context, qtx sqlc.Querier, args domain.LocationUpdateRequest) error {
	_, err := qtx.CreateCoordinateForDriver(ctx, sqlc.CreateCoordinateForDriverParams{
		EntityID:  args.DriverID,
		Address:   "",
		Latitude:  sqlc.NumericFromFloat(args.Latitude),
		Longitude: sqlc.NumericFromFloat(args.Longitude),
	})
	if err != nil {
		return err
	}

	return err
}

func moveLocationToHistory(ctx context.Context, qtx sqlc.Querier, args domain.LocationUpdateRequest) error {
	var (
		latitude  = sqlc.NumericFromFloat(args.Latitude)
		longitude = sqlc.NumericFromFloat(args.Longitude)
	)

	currLocation, err := qtx.GetDriverCurrentLocation(ctx, args.DriverID)
	if err == nil {
		latitude = currLocation.Latitude
		longitude = currLocation.Longitude
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	rideID := uuid.Nil
	if args.RideID != nil {
		rideID = *args.RideID
	}

	err = qtx.CreateLocationHistory(ctx, sqlc.CreateLocationHistoryParams{
		DriverID:       args.DriverID,
		Latitude:       latitude,
		Longitude:      longitude,
		AccuracyMeters: sqlc.NumericFromFloat(args.AccuracyMeters),
		SpeedKmh:       sqlc.NumericFromFloat(args.SpeedKmh),
		HeadingDegrees: sqlc.NumericFromFloat(args.HeadingDegrees),
		RideID:         rideID,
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

func completeRide(ctx context.Context, qtx sqlc.Querier, rideID uuid.UUID, finalFare float64) (sqlc.Ride, error) {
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
