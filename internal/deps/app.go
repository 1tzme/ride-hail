package deps

import (
	"ride-hail/internal/services/admin"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/services/ride"
)

type AppDeps struct {
	RideService   ride.RideService
	DriverService driver.DriverService
	AdminService  admin.AdminService
}

type appOption func(*AppDeps) error

func NewAppDeps(opts ...appOption) (*AppDeps, error) {
	deps := &AppDeps{}

	for _, opt := range opts {
		if err := opt(deps); err != nil {
			return nil, err
		}
	}

	return deps, nil
}
