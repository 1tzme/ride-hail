package admin

import (
	"context"
	"fmt"
	"ride-hail/pkg/sqlc"
)

type AdminService struct {
	queries *sqlc.Queries
}

func NewAdminService(queries *sqlc.Queries) *AdminService {
	return &AdminService{
		queries: queries,
	}
}

// GetSystemMetrics retrieves overall system statistics
func (s *AdminService) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	// For now, return mock data since we need to create SQL queries
	// TODO: Implement actual database queries
	
	// In production, you would query:
	// - COUNT rides WHERE status IN ('MATCHED', 'EN_ROUTE', 'ARRIVED', 'IN_PROGRESS')
	// - COUNT users WHERE role='DRIVER' AND status='AVAILABLE'
	// - COUNT users WHERE role='DRIVER' AND status='BUSY'
	// - COUNT rides WHERE DATE(requested_at) = CURRENT_DATE
	// - SUM final_fare WHERE DATE(completed_at) = CURRENT_DATE
	// - AVG wait times, durations, etc.
	
	metrics := &SystemMetrics{
		ActiveRides:              0,
		AvailableDrivers:         0,
		BusyDrivers:              0,
		TotalRidesToday:          0,
		TotalRevenueToday:        0.0,
		AverageWaitTimeMinutes:   0.0,
		AverageRideDurationMin:   0.0,
		CancellationRate:         0.0,
	}
	
	return metrics, nil
}

// GetDriverDistribution retrieves driver count by vehicle type
func (s *AdminService) GetDriverDistribution(ctx context.Context) (map[string]int, error) {
	// TODO: Query actual distribution from database
	// SELECT attrs->>'vehicle_type' as vtype, COUNT(*) 
	// FROM users 
	// WHERE role='DRIVER' AND status != 'OFFLINE'
	// GROUP BY attrs->>'vehicle_type'
	
	distribution := map[string]int{
		"ECONOMY": 0,
		"PREMIUM": 0,
		"XL":      0,
	}
	
	return distribution, nil
}

// GetActiveRides retrieves paginated list of active rides
func (s *AdminService) GetActiveRides(ctx context.Context, page, pageSize int) ([]ActiveRide, int, error) {
	// TODO: Implement actual query
	// SELECT rides with JOIN on users for passenger/driver info
	// WHERE status IN ('MATCHED', 'EN_ROUTE', 'ARRIVED', 'IN_PROGRESS')
	// ORDER BY requested_at DESC
	// LIMIT pageSize OFFSET (page-1)*pageSize
	
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	
	rides := []ActiveRide{}
	totalCount := 0
	
	return rides, totalCount, fmt.Errorf("not implemented yet")
}
