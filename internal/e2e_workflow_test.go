package integration_test

import (
	"context"
	"testing"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/deps"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/config"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
)

// TestIntegration_CompleteE2EWorkflowWithLocationTracking tests the complete
// end-to-end workflow including location tracking as specified in README
func TestIntegration_CompleteE2EWorkflowWithLocationTracking(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	t.Log("=== PHASE 1: INFRASTRUCTURE SETUP ===")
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
	rideService := ride.NewRideService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection)

	timestamp := time.Now().Format("20060102150405.000000")

	t.Log("=== PHASE 2: USER REGISTRATION (All Types) ===")

	// Register Passenger
	passengerEmail := "e2e_passenger_" + timestamp + "@example.com"
	passengerToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    passengerEmail,
		Password: "SecurePass123!",
		Attrs: map[string]string{
			"name":  "E2E Test Passenger",
			"phone": "+77771234567",
		},
	}, core.UserRolePassenger)
	if err != nil {
		t.Fatalf("Failed to register passenger: %v", err)
	}
	passengerClaims, _ := authService.ParseToken(passengerToken)
	passengerID := passengerClaims.UserID
	t.Logf("✓ Passenger registered: %s (ID: %s)", passengerEmail, passengerID)

	// Register Driver
	driverEmail := "e2e_driver_" + timestamp + "@example.com"
	driverToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    driverEmail,
		Password: "SecurePass123!",
		Attrs: map[string]string{
			"name":  "E2E Test Driver",
			"phone": "+77779876543",
		},
	}, core.UserRoleDriver)
	if err != nil {
		t.Fatalf("Failed to register driver: %v", err)
	}
	driverClaims, _ := authService.ParseToken(driverToken)
	driverID := driverClaims.UserID

	err = driverService.RegisterDriver(ctx, domain.RegisterDriverInput{
		UserID:        driverID,
		LicenseNumber: "LICE2E" + timestamp,
		VehicleType:   "ECONOMY",
		VehicleAttrs: map[string]any{
			"vehicle_make":  "Toyota",
			"vehicle_model": "Camry",
			"vehicle_color": "White",
			"vehicle_plate": "KZ 999 E2E",
		},
	})
	if err != nil {
		t.Fatalf("Failed to register driver: %v", err)
	}
	t.Logf("✓ Driver registered: %s (ID: %s)", driverEmail, driverID)

	// Register Admin
	adminEmail := "e2e_admin_" + timestamp + "@example.com"
	adminToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    adminEmail,
		Password: "SecurePass123!",
		Attrs:    map[string]string{"name": "E2E Test Admin"},
	}, core.UserRoleAdmin)
	if err != nil {
		t.Fatalf("Failed to register admin: %v", err)
	}
	adminClaims, _ := authService.ParseToken(adminToken)
	t.Logf("✓ Admin registered: %s (ID: %s)", adminEmail, adminClaims.UserID)

	t.Log("=== PHASE 3: DRIVER GOES ONLINE ===")

	// Verify driver is initially OFFLINE
	driverInfo, err := queries.GetDriverByID(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to get driver: %v", err)
	}
	if driverInfo.Status != core.DriverStatusOffline.String() {
		t.Errorf("Expected initial driver status OFFLINE, got %s", driverInfo.Status)
	}
	t.Logf("✓ Driver initial status: OFFLINE")

	// Driver goes online
	sessionID, err := driverService.Online(ctx, domain.OnlineRequest{
		DriverID:  driverID,
		Latitude:  43.240000,
		Longitude: 76.890000,
	})
	if err != nil {
		t.Fatalf("Failed to bring driver online: %v", err)
	}
	t.Logf("✓ Driver online (session: %s) at location (43.240000, 76.890000)", sessionID)

	// Verify driver status changed to AVAILABLE
	driverInfo, _ = queries.GetDriverByID(ctx, driverID)
	if driverInfo.Status != core.DriverStatusAvailable.String() {
		t.Errorf("Expected driver status AVAILABLE, got %s", driverInfo.Status)
	}

	t.Log("=== PHASE 4: PASSENGER CREATES RIDE REQUEST ===")

	rideReq := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	rideResp, err := rideService.CreateRide(ctx, rideReq)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}
	rideID, _ := uuid.FromString(rideResp.RideID)
	t.Logf("✓ Ride created: %s (status: %s, estimated fare: %.2f)",
		rideResp.RideNumber, rideResp.Status, rideResp.EstimatedFare)

	// Verify ride is in REQUESTED state
	if rideResp.Status != core.RideStatusRequested.String() {
		t.Errorf("Expected ride status REQUESTED, got %s", rideResp.Status)
	}

	t.Log("=== PHASE 5: DRIVER MATCHING AND ACCEPTANCE ===")

	// Simulate driver match (in production this happens via message queue)
	matchedStatus := core.RideStatusMatched.String()
	err = queries.UpdateRideDriver(ctx, sqlc.UpdateRideDriverParams{
		ID:       rideID,
		DriverID: &driverID,
		Status:   &matchedStatus,
	})
	if err != nil {
		t.Fatalf("Failed to match driver: %v", err)
	}
	t.Logf("✓ Driver matched to ride")

	// Verify ride status updated to MATCHED
	dbRide, _ := queries.GetRideByID(ctx, rideID)
	if dbRide.Status == nil || *dbRide.Status != core.RideStatusMatched.String() {
		t.Errorf("Expected ride status MATCHED, got %v", dbRide.Status)
	}

	t.Log("=== PHASE 6: DRIVER EN_ROUTE WITH LOCATION TRACKING ===")

	// Update driver status to EN_ROUTE
	err = queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusEnRoute.String(),
		ID:     driverID,
	})
	if err != nil {
		t.Fatalf("Failed to update driver to EN_ROUTE: %v", err)
	}

	// Update ride status to EN_ROUTE
	enRouteStatus := core.RideStatusEnRoute.String()
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		Status: &enRouteStatus,
		ID:     rideID,
	})
	if err != nil {
		t.Fatalf("Failed to update ride to EN_ROUTE: %v", err)
	}
	t.Logf("✓ Driver EN_ROUTE to pickup location")

	// Simulate location updates during EN_ROUTE
	locationUpdates := []struct {
		lat float64
		lng float64
	}{
		{43.239500, 76.889500}, // Moving towards pickup
		{43.239000, 76.889200},
		{43.238900, 76.889700},
	}

	for i, loc := range locationUpdates {
		_, err = driverService.Location(ctx, domain.LocationUpdateRequest{
			DriverID:        driverID,
			Latitude:        loc.lat,
			Longitude:       loc.lng,
			AccuracyMeters:  5.0,
			SpeedKmh:        30.0 + float64(i)*5.0,
			HeadingDegrees:  180.0,
		})
		if err != nil {
			t.Errorf("Location update %d failed: %v", i+1, err)
		}
		t.Logf("✓ Location update %d: (%.6f, %.6f)", i+1, loc.lat, loc.lng)
		time.Sleep(100 * time.Millisecond) // Simulate real-time updates
	}

	t.Log("=== PHASE 7: DRIVER ARRIVED AT PICKUP ===")

	// Update ride status to ARRIVED
	arrivedStatus := core.RideStatusArrived.String()
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		Status: &arrivedStatus,
		ID:     rideID,
	})
	if err != nil {
		t.Fatalf("Failed to update to ARRIVED: %v", err)
	}
	t.Logf("✓ Driver ARRIVED at pickup location")

	t.Log("=== PHASE 8: RIDE IN_PROGRESS WITH LOCATION TRACKING ===")

	// Update statuses to IN_PROGRESS
	err = queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusBusy.String(),
		ID:     driverID,
	})
	if err != nil {
		t.Fatalf("Failed to update driver to BUSY: %v", err)
	}

	inProgressStatus := core.RideStatusInProgress.String()
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		Status: &inProgressStatus,
		ID:     rideID,
	})
	if err != nil {
		t.Fatalf("Failed to update ride to IN_PROGRESS: %v", err)
	}
	t.Logf("✓ Ride IN_PROGRESS")

	// Simulate location updates during ride
	rideLocationUpdates := []struct {
		lat float64
		lng float64
	}{
		{43.235000, 76.885000}, // Moving towards destination
		{43.230000, 76.870000},
		{43.225000, 76.860000},
		{43.222015, 76.851511}, // Arrived at destination
	}

	for i, loc := range rideLocationUpdates {
		_, err = driverService.Location(ctx, domain.LocationUpdateRequest{
			DriverID:        driverID,
			Latitude:        loc.lat,
			Longitude:       loc.lng,
			AccuracyMeters:  5.0,
			SpeedKmh:        40.0 + float64(i)*3.0,
			HeadingDegrees:  200.0,
		})
		if err != nil {
			t.Errorf("Ride location update %d failed: %v", i+1, err)
		}
		t.Logf("✓ Ride progress update %d: (%.6f, %.6f)", i+1, loc.lat, loc.lng)
		time.Sleep(100 * time.Millisecond)
	}

	t.Log("=== PHASE 9: RIDE COMPLETED ===")

	// Update ride status to COMPLETED
	completedStatus := core.RideStatusCompleted.String()
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		Status: &completedStatus,
		ID:     rideID,
	})
	if err != nil {
		t.Fatalf("Failed to complete ride: %v", err)
	}

	// Driver returns to AVAILABLE
	err = queries.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusAvailable.String(),
		ID:     driverID,
	})
	if err != nil {
		t.Fatalf("Failed to return driver to AVAILABLE: %v", err)
	}
	t.Logf("✓ Ride COMPLETED, driver returned to AVAILABLE")

	// Verify final states
	finalRide, _ := queries.GetRideByID(ctx, rideID)
	if finalRide.Status == nil || *finalRide.Status != core.RideStatusCompleted.String() {
		t.Errorf("Expected final ride status COMPLETED, got %v", finalRide.Status)
	}

	finalDriver, _ := queries.GetDriverByID(ctx, driverID)
	if finalDriver.Status != core.DriverStatusAvailable.String() {
		t.Errorf("Expected final driver status AVAILABLE, got %s", finalDriver.Status)
	}

	t.Log("=== PHASE 10: DRIVER GOES OFFLINE ===")

	_, err = driverService.Offline(ctx, driverID)
	if err != nil {
		t.Fatalf("Failed to take driver offline: %v", err)
	}

	finalDriver, _ = queries.GetDriverByID(ctx, driverID)
	if finalDriver.Status != core.DriverStatusOffline.String() {
		t.Errorf("Expected driver status OFFLINE, got %s", finalDriver.Status)
	}
	t.Logf("✓ Driver went OFFLINE")

	t.Log("=== ✅ COMPLETE E2E WORKFLOW WITH LOCATION TRACKING PASSED ===")
}
