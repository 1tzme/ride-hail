package repository

import (
	"context"

	"ride-hail/pkg/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

// sqlcAdminRepository implements AdminRepository using sqlc
type sqlcAdminRepository struct {
	queries *sqlc.Queries
}

func NewAdminRepository(queries *sqlc.Queries) AdminRepository {
	return &sqlcAdminRepository{queries: queries}
}

func (r *sqlcAdminRepository) GetActiveRidesCount(ctx context.Context) (int64, error) {
	return r.queries.GetActiveRidesCount(ctx)
}

func (r *sqlcAdminRepository) GetAvailableDriversCount(ctx context.Context) (int64, error) {
	return r.queries.GetAvailableDriversCount(ctx)
}

func (r *sqlcAdminRepository) GetBusyDriversCount(ctx context.Context) (int64, error) {
	return r.queries.GetBusyDriversCount(ctx)
}

func (r *sqlcAdminRepository) GetTodayRidesCount(ctx context.Context) (int64, error) {
	return r.queries.GetTodayRidesCount(ctx)
}

func (r *sqlcAdminRepository) GetTodayRevenue(ctx context.Context) (float64, error) {
	revenue, err := r.queries.GetTodayRevenue(ctx)
	if err != nil {
		return 0, err
	}
	return numericToFloat64(revenue), nil
}

func (r *sqlcAdminRepository) GetAverageWaitTime(ctx context.Context) (float64, error) {
	waitTime, err := r.queries.GetAverageWaitTime(ctx)
	if err != nil {
		return 0, err
	}
	return numericToFloat64(waitTime), nil
}

func (r *sqlcAdminRepository) GetAverageRideDuration(ctx context.Context) (float64, error) {
	duration, err := r.queries.GetAverageRideDuration(ctx)
	if err != nil {
		return 0, err
	}
	return numericToFloat64(duration), nil
}

func (r *sqlcAdminRepository) GetCancellationRate(ctx context.Context) (float64, error) {
	rate, err := r.queries.GetCancellationRate(ctx)
	if err != nil {
		return 0, err
	}
	
	if rate == nil {
		return 0, nil
	}
	
	if val, ok := rate.(float64); ok {
		return val, nil
	}
	
	return 0, nil
}

// Helper function to convert pgtype.Numeric or interface{} to float64
func numericToFloat64(val interface{}) float64 {
	if val == nil {
		return 0
	}

	switch v := val.(type) {
	case pgtype.Numeric:
		if !v.Valid {
			return 0
		}
		f64, _ := v.Float64Value()
		return f64.Float64
	case float64:
		return v
	default:
		return 0
	}
}
