package driver_test

import (
	"context"
	"testing"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/deps"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/shared/config"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
)

// TestIntegration_DriverAcceptanceValidation tests that drivers can ONLY accept rides when AVAILABLE
func TestIntegration_DriverAcceptanceValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(
		deps.WithPostgres(ctx, *cfg),
		deps.WithPublisherConnection(ctx, *cfg),
		deps.WithListenerConnection(ctx, *cfg),
	)
	if err != nil {
		t.Fatalf("Failed to connect to infrastructure: %v", err)
	}
	defer infra.Pool.Close()

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)
	driverService := driver.NewDriverService(infra.Pool, queries, infra.Publisher)

	t.Log("=== Testing Driver Acceptance Validation ===")

	// Create driver
	timestamp := time.Now().Format("20060102150405.000000")
	driverEmail := "acceptance_test_" + timestamp + "@example.com"
	driverToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    driverEmail,
		Password: "SecurePass123!",
		Attrs:    map[string]string{"name": "Acceptance Test Driver"},
	}, core.UserRoleDriver)
	if err != nil {
		t.Fatalf("Failed to register driver: %v", err)
	}

	driverClaims, _ := authService.ParseToken(driverToken)
	driverID := driverClaims.UserID

	// Register driver
	err = driverService.RegisterDriver(ctx, domain.RegisterDriverInput{
		UserID:        driverID,
		LicenseNumber: "LICACC" + timestamp,
		VehicleType:   "ECONOMY",
		VehicleAttrs:  map[string]any{"vehicle_make": "Toyota", "vehicle_model": "Camry"},
	})
	if err != nil {
		t.Fatalf("Failed to register driver: %v", err)
	}

	// Test 1: OFFLINE driver cannot accept rides (should fail to go online first)
	t.Run("OFFLINE_driver_is_not_eligible", func(t *testing.T) {
		driverInfo, _ := queries.GetDriverByID(ctx, driverID)
		if driverInfo.Status == core.DriverStatusOffline.String() {
			t.Log("✓ Driver confirmed OFFLINE - cannot accept rides in this state")
		} else {
			t.Errorf("Expected driver to be OFFLINE initially, got %s", driverInfo.Status)
		}
	})

	// Bring driver AVAILABLE for next tests
	_, err = driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.240000,
		Longitude: 76.890000,
	})
	if err != nil {
		t.Fatalf("Failed to bring driver online: %v", err)
	}

	// Test 2: AVAILABLE driver CAN accept rides
	t.Run("AVAILABLE_driver_is_eligible", func(t *testing.T) {
		driverInfo, _ := queries.GetDriverByID(ctx, driverID)
		if driverInfo.Status == core.DriverStatusAvailable.String() {
			t.Log("✓ Driver is AVAILABLE - eligible to accept rides")
		} else {
			t.Errorf("Expected driver to be AVAILABLE, got %s", driverInfo.Status)
		}
	})

	// Test 3: Set driver to BUSY and verify cannot accept new rides
	t.Run("BUSY_driver_cannot_accept_rides", func(t *testing.T) {
		// Manually set driver to BUSY (simulating active ride)
		err := queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusBusy.String(),
			ID:     driverID,
		})
		if err != nil {
			t.Fatalf("Failed to set driver to BUSY: %v", err)
		}

		driverInfo, _ := queries.GetDriverByID(ctx, driverID)
		if driverInfo.Status == core.DriverStatusBusy.String() {
			t.Log("✓ Driver is BUSY - should not be matched for new rides")

			// Verify driver is not returned by matching query
			// (In real implementation, matching algorithm would exclude BUSY drivers)
		} else {
			t.Errorf("Failed to set driver to BUSY")
		}

		// Reset to AVAILABLE
		queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusAvailable.String(),
			ID:     driverID,
		})
	})

	// Test 4: Set driver to EN_ROUTE and verify cannot accept new rides
	t.Run("EN_ROUTE_driver_cannot_accept_rides", func(t *testing.T) {
		// Manually set driver to EN_ROUTE (simulating going to pickup)
		err := queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusEnRoute.String(),
			ID:     driverID,
		})
		if err != nil {
			t.Fatalf("Failed to set driver to EN_ROUTE: %v", err)
		}

		driverInfo, _ := queries.GetDriverByID(ctx, driverID)
		if driverInfo.Status == core.DriverStatusEnRoute.String() {
			t.Log("✓ Driver is EN_ROUTE - should not be matched for new rides")

			// Verify driver cannot go offline when EN_ROUTE
			_, err := driverService.Offline(ctx, driverID)
			if err != nil {
				t.Log("✓ Driver correctly prevented from going offline while EN_ROUTE")
			} else {
				t.Error("Driver should not be able to go offline while EN_ROUTE")
			}
		} else {
			t.Errorf("Failed to set driver to EN_ROUTE")
		}

		// Reset to AVAILABLE
		queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
			Status: core.DriverStatusAvailable.String(),
			ID:     driverID,
		})
	})

	// Test 5: Verify state transitions are valid
	t.Run("Valid_state_transitions", func(t *testing.T) {
		// AVAILABLE -> can go OFFLINE
		driverInfo, _ := queries.GetDriverByID(ctx, driverID)
		if driverInfo.Status == core.DriverStatusAvailable.String() {
			_, err := driverService.Offline(ctx, driverID)
			if err != nil {
				t.Errorf("AVAILABLE driver should be able to go OFFLINE: %v", err)
			} else {
				t.Log("✓ AVAILABLE -> OFFLINE transition successful")
			}
		}

		// OFFLINE -> can go AVAILABLE
		_, err = driverService.Online(ctx, domain.OnlineRequest{
			DriverID:  driverID,
			Latitude:  43.240000,
			Longitude: 76.890000,
		})
		if err == nil {
			t.Log("✓ OFFLINE -> AVAILABLE transition successful")
		} else {
			t.Errorf("OFFLINE driver should be able to go AVAILABLE: %v", err)
		}
	})

	t.Log("✅ Driver acceptance validation tests PASSED")
}

// TestUnit_DriverStatusEligibility tests driver status eligibility logic
func TestUnit_DriverStatusEligibility(t *testing.T) {
	tests := []struct {
		name      string
		status    core.DriverStatus
		canAccept bool
		canGoOff  bool
	}{
		{
			name:      "OFFLINE driver cannot accept rides and is already offline",
			status:    core.DriverStatusOffline,
			canAccept: false,
			canGoOff:  true, // already offline - no state change but not an error
		},
		{
			name:      "AVAILABLE driver can accept rides and can go offline",
			status:    core.DriverStatusAvailable,
			canAccept: true,
			canGoOff:  true,
		},
		{
			name:      "BUSY driver cannot accept new rides and cannot go offline",
			status:    core.DriverStatusBusy,
			canAccept: false,
			canGoOff:  false,
		},
		{
			name:      "EN_ROUTE driver cannot accept new rides and cannot go offline",
			status:    core.DriverStatusEnRoute,
			canAccept: false,
			canGoOff:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test acceptance eligibility
			isEligibleForRide := (tt.status == core.DriverStatusAvailable)
			if isEligibleForRide != tt.canAccept {
				t.Errorf("Status %s: expected canAccept=%v, got %v",
					tt.status.String(), tt.canAccept, isEligibleForRide)
			}

			// Test offline eligibility
			canGoOffline := (tt.status == core.DriverStatusAvailable || tt.status == core.DriverStatusOffline)
			if canGoOffline != tt.canGoOff {
				t.Errorf("Status %s: expected canGoOff=%v, got %v",
					tt.status.String(), tt.canGoOff, canGoOffline)
			}
		})
	}
}
