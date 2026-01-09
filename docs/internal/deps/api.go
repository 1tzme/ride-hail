package deps

import (
	"ride-hail/services/admin"
	"ride-hail/services/driver"
	"ride-hail/services/ride"
)

type ApiDeps struct {
	RideApi   ride.RideApi
	DriverApi driver.DriverApi
	AdminApi  admin.AdminApi
}

type apiOption func(*ApiDeps) error

func NewApiDeps(opts ...apiOption) (*ApiDeps, error) {
	deps := &ApiDeps{}

	for _, opt := range opts {
		if err := opt(deps); err != nil {
			return nil, err
		}
	}

	return deps, nil
}
