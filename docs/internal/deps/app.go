package deps

import (
	"ride-hail/services/admin"
	"ride-hail/services/driver"
	"ride-hail/services/ride"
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
