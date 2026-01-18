package ride

import (
	"context"
	"ride-hail/internal/services/ride/models"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
)

func createCoordinatesRecord(ctx context.Context, qtx sqlc.Querier, args models.CreateRideRequest) (id uuid.UUID, err error) {
	coordinate, err := qtx.CreateCoordinate(ctx, sqlc.CreateCoordinateParams{
		EntityID:   args.PassengerID,
		EntityType: core.UserRolePassenger.String(),
		Address:    args.PickupAddress,
		Latitude:   sqlc.NumericFromFloat(args.PickupLat),
		Longitude:  sqlc.NumericFromFloat(args.PickupLng),
	})
	if err != nil {
		return uuid.Nil, err
	}

	return coordinate.ID, nil
}
