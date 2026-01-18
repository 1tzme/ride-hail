package domain

import (
	"time"

	"ride-hail/internal/shared/core"
	sharedmodels "ride-hail/internal/shared/shared_models"
	"ride-hail/pkg/uuid"
)

type Driver struct {
	ID            uuid.UUID
	Status        core.DriverStatus
	VehicleType   string
	IsVerified    bool
	Rating        float64
	TotalRides    int
	CurrentRideID uuid.UUID
	Location      sharedmodels.Location
	SessionID     uuid.UUID
}
type DriverSession struct {
	ID            uuid.UUID
	DriverID      uuid.UUID
	StartedAt     time.Time
	EndedAt       *time.Time
	TotalRides    int
	TotalEarnings float64
	DurationHours float64
}

func (d *Driver) CanGoOnline() bool {
	return d.IsVerified && d.Status == core.DriverStatusOffline
}

func (d *Driver) CanGoOffline() bool {
	return d.Status == core.DriverStatusAvailable && d.CurrentRideID == uuid.Nil
}

func (d *Driver) CanAcceptRide() bool {
	return d.Status == core.DriverStatusAvailable &&
		d.IsVerified &&
		d.CurrentRideID == uuid.Nil &&
		d.Location != (sharedmodels.Location{})
}
