package repository

import (
	"context"
)

// AdminRepository defines business-focused operations for admin metrics
type AdminRepository interface {
	GetActiveRidesCount(ctx context.Context) (int64, error)
	GetAvailableDriversCount(ctx context.Context) (int64, error)
	GetBusyDriversCount(ctx context.Context) (int64, error)
	GetTodayRidesCount(ctx context.Context) (int64, error)
	GetTodayRevenue(ctx context.Context) (float64, error)
	GetAverageWaitTime(ctx context.Context) (float64, error)
	GetAverageRideDuration(ctx context.Context) (float64, error)
	GetCancellationRate(ctx context.Context) (float64, error)
}
