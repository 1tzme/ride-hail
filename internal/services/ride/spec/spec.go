package ride_spec

import "ride-hail/pkg/sqlc"

type RideSpec struct {
	queries *sqlc.Queries
}

func NewRideSpec(queries *sqlc.Queries) *RideSpec {
	return &RideSpec{
		queries: queries,
	}
}
