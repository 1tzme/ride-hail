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
	"ride-hail/pkg/uuid"
)

// setupDriverTest creates test infrastructure for driver tests
func setupDriverTest(t *testing.T) (*sqlc.Queries, *driver.DriverService, uuid.UUID, context.Context, func()) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	cfg, err := config.LoadConfig()
	if err != nil {
		cancel()
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(
		deps.WithPostgres(ctx, *cfg),
		deps.WithPublisherConnection(ctx, *cfg),
	)
	if err != nil {
		cancel()
		t.Fatalf("Failed to connect to infrastructure: %v", err)
	}

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)

	// Create test driver user
	email := "driver_status_test_" + time.Now().Format("20060102150405.000000") + "@example.com"
	password := "TestPass123!"

	token, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    email,
		Password: password,
		Attrs: map[string]string{
			"name":  "Test Driver Status",
			"phone": "+77771234567",
		},
	}, core.UserRoleDriver)
	if err != nil {
		infra.Pool.Close()
		cancel()
		t.Fatalf("Failed to create driver user: %v", err)
	}

	claims, err := authService.ParseToken(token)
	if err != nil {
		infra.Pool.Close()
		cancel()
		t.Fatalf("Failed to parse token: %v", err)
	}

	driverID := claims.UserID

	// Register driver
	driverService := driver.NewDriverService(infra.Pool, queries, infra.Publisher)

	vehicleAttrs := map[string]any{
		"vehicle_make":  "Toyota",
		"vehicle_model": "Camry",
		"vehicle_color": "White",
		"vehicle_plate": "TEST123",
		"vehicle_year":  2020,
	}

	err = driverService.RegisterDriver(ctx, domain.RegisterDriverInput{
		UserID:        driverID,
		LicenseNumber: "LIC" + time.Now().Format("20060102150405.000000"),
		VehicleType:   "ECONOMY",
		VehicleAttrs:  vehicleAttrs,
	})
	if err != nil {
		infra.Pool.Close()
		cancel()
		t.Fatalf("Failed to register driver: %v", err)
	}

	cleanup := func() {
		infra.Pool.Close()
		cancel()
	}

	return queries, driverService, driverID, ctx, cleanup
}

// TestIntegration_DriverGoOnline tests driver going online
func TestIntegration_DriverGoOnline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// Driver should start as OFFLINE
	driverInfo, err := queries.GetDriverByID(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to get driver: %v", err)
	}

	if driverInfo.Status != core.DriverStatusOffline.String() {
		t.Errorf("Expected driver status OFFLINE, got %s", driverInfo.Status)
	}

	// Go online
	sessionID, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err != nil {
		t.Fatalf("Failed to go online: %v", err)
	}

	if sessionID == uuid.Nil {
		t.Fatal("Session ID should not be nil")
	}

	// Verify driver status is now AVAILABLE
	driverInfo, err = queries.GetDriverByID(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to get driver after going online: %v", err)
	}

	if driverInfo.Status != core.DriverStatusAvailable.String() {
		t.Errorf("Expected driver status AVAILABLE after going online, got %s", driverInfo.Status)
	}

	// Verify driver session was created
	session, err := queries.GetCurrentDriverSession(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to get driver session: %v", err)
	}

	if session.ID != sessionID {
		t.Errorf("Expected session ID %s, got %s", sessionID, session.ID)
	}

	t.Logf("✓ Driver went online successfully with session ID: %s", sessionID)
}

// TestIntegration_DriverGoOffline tests driver going offline
func TestIntegration_DriverGoOffline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// Go online first
	_, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err != nil {
		t.Fatalf("Failed to go online: %v", err)
	}

	// Go offline
	summary, err := driverService.Offline(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to go offline: %v", err)
	}

	// Verify driver status is now OFFLINE
	driverInfo, err := queries.GetDriverByID(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to get driver after going offline: %v", err)
	}

	if driverInfo.Status != core.DriverStatusOffline.String() {
		t.Errorf("Expected driver status OFFLINE, got %s", driverInfo.Status)
	}

	// Verify session summary
	if summary.SessionSummary == nil {
		t.Error("Expected session summary, got nil")
	} else {
		t.Logf("✓ Driver went offline successfully. Session summary: Duration=%.1f hours, Rides=%d, Earnings=%.2f",
			summary.SessionSummary.DurationHours, summary.SessionSummary.RidesCompleted, summary.SessionSummary.Earnings)
	}
}

// TestIntegration_DriverCannotGoOnlineTwice tests that driver cannot go online if already online
func TestIntegration_DriverCannotGoOnlineTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// First go online
	_, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err != nil {
		t.Fatalf("Failed to go online first time: %v", err)
	}

	// Try to go online again
	_, err = driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err == nil {
		t.Fatal("Expected error when going online twice, got nil")
	}

	t.Logf("✓ Driver correctly prevented from going online twice: %v", err)
}

// TestIntegration_DriverStatusConstraints tests driver status validation
func TestIntegration_DriverStatusConstraints(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	tests := []struct {
		name           string
		initialStatus  string
		shouldBeOnline bool
		errorExpected  bool
	}{
		{
			name:           "OFFLINE driver can go online",
			initialStatus:  core.DriverStatusOffline.String(),
			shouldBeOnline: true,
			errorExpected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set driver status
			err := queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
				Status: tt.initialStatus,
				ID:     driverID,
			})
			if err != nil {
				t.Fatalf("Failed to set driver status: %v", err)
			}

			// Try to go online
			_, err = driverService.Online(ctx, domain.OnlineRequest{
				DriverID:  driverID,
				Latitude:  43.238949,
				Longitude: 76.889709,
			})

			if tt.errorExpected && err == nil {
				t.Errorf("Expected error for status %s, got nil", tt.initialStatus)
			}

			if !tt.errorExpected && err != nil {
				t.Errorf("Did not expect error for status %s, got %v", tt.initialStatus, err)
			}
		})
	}

	t.Log("✓ Driver status constraints validated")
}

// TestIntegration_BusyDriverCannotGoOffline tests that busy driver has constraints
func TestIntegration_BusyDriverCannotGoOffline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// Go online first
	_, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err != nil {
		t.Fatalf("Failed to go online: %v", err)
	}

	// Manually set driver to BUSY (simulating accepting a ride)
	err = queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusBusy.String(),
		ID:     driverID,
	})
	if err != nil {
		t.Fatalf("Failed to set BUSY status: %v", err)
	}

	// Try to go offline while BUSY
	_, err = driverService.Offline(ctx, driverID)
	if err == nil {
		t.Fatal("Expected error when going offline while BUSY, got nil")
	}

	t.Logf("✓ BUSY driver correctly prevented from going offline: %v", err)
}

// TestIntegration_DriverLocationUpdate tests location update functionality
func TestIntegration_DriverLocationUpdate(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// Go online first
	_, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.238949,
		Longitude: 76.889709,
	})
	if err != nil {
		t.Fatalf("Failed to go online: %v", err)
	}

	// Update location
	newLat := 43.240000
	newLng := 76.890000

	coordinateID, err := driverService.Location(ctx, domain.LocationUpdateRequest{
		DriverID:       driverID,
		Latitude:       newLat,
		Longitude:      newLng,
		AccuracyMeters: 5.0,
		SpeedKmh:       45.0,
		HeadingDegrees: 180.0,
	})
	if err != nil {
		t.Fatalf("Failed to update location: %v", err)
	}

	if coordinateID == uuid.Nil {
		t.Fatal("Coordinate ID should not be nil")
	}

	// Verify location was recorded (coordinate ID returned)
	t.Logf("✓ Location updated successfully with coordinate ID: %s", coordinateID)
	t.Logf("  New position: lat=%.6f, lng=%.6f, speed=%.1f km/h, heading=%.0f°",
		newLat, newLng, 45.0, 180.0)
}

// TestIntegration_OfflineDriverCannotUpdateLocation tests offline driver cannot update location
func TestIntegration_OfflineDriverCannotUpdateLocation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, driverService, driverID, ctx, cleanup := setupDriverTest(t)
	defer cleanup()

	// Driver starts as OFFLINE, try to update location
	_, err := driverService.Location(ctx, domain.LocationUpdateRequest{
		DriverID:  driverID,
		Latitude:  43.240000,
		Longitude: 76.890000,
	})
	if err == nil {
		t.Fatal("Expected error when updating location while OFFLINE, got nil")
	}

	t.Logf("✓ OFFLINE driver correctly prevented from updating location: %v", err)
}
