package ride_test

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

// setupInvalidTransitionTest creates a test environment with passenger, driver, and ride service
func setupInvalidTransitionTest(t *testing.T) (
	*sqlc.Queries,
	*ride.RideService,
	*driver.DriverService,
	uuid.UUID,
	uuid.UUID,
	context.Context,
	func(),
) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)

	cfg, err := config.LoadConfig()
	if err != nil {
		cancel()
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(
		deps.WithPostgres(ctx, *cfg),
		deps.WithPublisherConnection(ctx, *cfg),
		deps.WithListenerConnection(ctx, *cfg),
	)
	if err != nil {
		cancel()
		t.Fatalf("Failed to connect to infrastructure: %v", err)
	}

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)
	rideService := ride.NewRideService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection)
	driverService := driver.NewDriverService(infra.Pool, queries, infra.Publisher)

	timestamp := time.Now().Format("20060102150405.000000")

	// Create passenger
	passengerEmail := "invalid_trans_pass_" + timestamp + "@example.com"
	passengerToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    passengerEmail,
		Password: "TestPass123!",
		Attrs:    map[string]string{"name": "Invalid Transition Test Passenger"},
	}, core.UserRolePassenger)
	if err != nil {
		cancel()
		infra.Pool.Close()
		t.Fatalf("Failed to create passenger: %v", err)
	}
	passengerClaims, _ := authService.ParseToken(passengerToken)
	passengerID := passengerClaims.UserID

	// Create driver
	driverEmail := "invalid_trans_driver_" + timestamp + "@example.com"
	driverToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    driverEmail,
		Password: "TestPass123!",
		Attrs:    map[string]string{"name": "Invalid Transition Test Driver"},
	}, core.UserRoleDriver)
	if err != nil {
		cancel()
		infra.Pool.Close()
		t.Fatalf("Failed to create driver: %v", err)
	}
	driverClaims, _ := authService.ParseToken(driverToken)
	driverID := driverClaims.UserID

	// Register driver
	driverService.RegisterDriver(ctx, domain.RegisterDriverInput{
		UserID:        driverID,
		LicenseNumber: "LICINV" + timestamp,
		VehicleType:   "ECONOMY",
		VehicleAttrs:  map[string]any{"vehicle_make": "Toyota", "vehicle_model": "Camry"},
	})

	cleanup := func() {
		infra.Pool.Close()
		infra.ListenerConnection.Close()
		cancel()
	}

	return queries, rideService, driverService, passengerID, driverID, ctx, cleanup
}

// TestInvalidStateTransition_REQUESTED_to_IN_PROGRESS tests that rides cannot skip from REQUESTED to IN_PROGRESS
func TestInvalidStateTransition_REQUESTED_to_IN_PROGRESS(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	// Create ride (status will be REQUESTED)
	rideResp, err := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Attempt to directly update to IN_PROGRESS (should fail business logic)
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusInProgress)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT transition from REQUESTED to IN_PROGRESS without MATCHED")
	} else {
		t.Logf("✓ PASS: REQUESTED → IN_PROGRESS transition prevented: %v", err)
	}
}

// TestInvalidStateTransition_REQUESTED_to_COMPLETED tests that rides cannot skip directly to COMPLETED
func TestInvalidStateTransition_REQUESTED_to_COMPLETED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Attempt to jump to COMPLETED
	err := rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusCompleted)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT transition from REQUESTED to COMPLETED")
	} else {
		t.Logf("✓ PASS: REQUESTED → COMPLETED transition prevented: %v", err)
	}
}

// TestInvalidStateTransition_MATCHED_to_REQUESTED tests backward transitions are prevented
func TestInvalidStateTransition_MATCHED_to_REQUESTED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, driverID, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Progress to MATCHED using validated method
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)
	if err != nil {
		t.Fatalf("Failed to transition to MATCHED: %v", err)
	}

	// Attempt to go back to REQUESTED
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusRequested)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT transition backward from MATCHED to REQUESTED")
	} else {
		t.Logf("✓ PASS: MATCHED → REQUESTED backward transition prevented: %v", err)
	}
}

// TestInvalidStateTransition_COMPLETED_to_CANCELLED tests completed rides cannot be cancelled
func TestInvalidStateTransition_COMPLETED_to_CANCELLED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, driverID, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Progress to COMPLETED using validated methods
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)
	if err != nil {
		t.Fatalf("Failed to transition to MATCHED: %v", err)
	}

	// Transition through required states to reach COMPLETED
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusEnRoute)
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusArrived)
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusInProgress)
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusCompleted)

	// Attempt to cancel a completed ride
	_, err = rideService.CancelRide(ctx, rideID, passengerID, "Changed my mind")

	if err == nil {
		t.Error("❌ FAIL: Should NOT be able to cancel a COMPLETED ride")
	} else {
		t.Log("✓ PASS: COMPLETED → CANCELLED transition prevented (cannot cancel completed rides)")
	}
}

// TestInvalidStateTransition_CANCELLED_to_MATCHED tests cancelled rides cannot be resurrected
func TestInvalidStateTransition_CANCELLED_to_MATCHED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Cancel the ride
	rideService.CancelRide(ctx, rideID, passengerID, "Changed my mind")

	// Attempt to resurrect by setting to MATCHED
	driverID := uuid.New()
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)

	if err == nil {
		t.Error("❌ FAIL: Cancelled ride should NOT be resurrected to MATCHED")
	} else {
		t.Logf("✓ PASS: CANCELLED → MATCHED resurrection prevented: %v", err)
	}
}

// TestInvalidStateTransition_IN_PROGRESS_to_MATCHED tests ride cannot go backward from IN_PROGRESS
func TestInvalidStateTransition_IN_PROGRESS_to_MATCHED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, driverID, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Progress through states to IN_PROGRESS using validated methods
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)
	if err != nil {
		t.Fatalf("Failed to transition to MATCHED: %v", err)
	}
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusEnRoute)
	rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusArrived)
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusInProgress)
	if err != nil {
		t.Fatalf("Failed to transition to IN_PROGRESS: %v", err)
	}

	// Attempt to go back to MATCHED
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusMatched)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT go backward from IN_PROGRESS to MATCHED")
	} else {
		t.Logf("✓ PASS: IN_PROGRESS → MATCHED backward transition prevented: %v", err)
	}
}

// TestInvalidStateTransition_START_before_MATCHED tests ride cannot start without being matched
func TestInvalidStateTransition_START_before_MATCHED(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Attempt to start ride while still REQUESTED (no driver matched)
	err := rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusInProgress)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT start (IN_PROGRESS) before being MATCHED with driver")
	} else {
		t.Logf("✓ PASS: START prevented before MATCHED: %v", err)
	}
}

// TestInvalidStateTransition_COMPLETE_before_START tests ride cannot complete without starting
func TestInvalidStateTransition_COMPLETE_before_START(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, driverID, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Match driver but don't start
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)
	if err != nil {
		t.Fatalf("Failed to transition to MATCHED: %v", err)
	}

	// Attempt to complete without going through IN_PROGRESS
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusCompleted)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT complete (COMPLETED status) without going through IN_PROGRESS first")
	} else {
		t.Logf("✓ PASS: COMPLETE prevented before START: %v", err)
	}
}

// TestInvalidStateTransition_ARRIVED_without_EN_ROUTE tests driver cannot arrive without going en route
func TestInvalidStateTransition_ARRIVED_without_EN_ROUTE(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, driverID, ctx, cleanup := setupInvalidTransitionTest(t)
	defer cleanup()

	rideResp, _ := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Test Pickup",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Test Destination",
		VehicleType:   "ECONOMY",
	})

	rideID, _ := uuid.FromString(rideResp.RideID)

	// Match driver
	err := rideService.UpdateRideDriverValidated(ctx, rideID, driverID, core.RideStatusMatched)
	if err != nil {
		t.Fatalf("Failed to transition to MATCHED: %v", err)
	}

	// Attempt to jump directly to ARRIVED (skipping EN_ROUTE)
	err = rideService.UpdateRideStatusValidated(ctx, rideID, core.RideStatusArrived)

	if err == nil {
		t.Error("❌ FAIL: Ride should NOT transition to ARRIVED without EN_ROUTE")
	} else {
		t.Logf("✓ PASS: ARRIVED prevented without EN_ROUTE: %v", err)
	}
}

// TestInvalidStateTransition_Summary runs all invalid transition tests
func TestInvalidStateTransition_Summary(t *testing.T) {
	t.Log("=== Invalid State Transition Tests Summary ===")
	t.Log("These tests verify the ride state machine prevents invalid transitions")
	t.Log("")
	t.Log("Valid state flow:")
	t.Log("  REQUESTED → MATCHED → EN_ROUTE → ARRIVED → IN_PROGRESS → COMPLETED")
	t.Log("               ↓")
	t.Log("          CANCELLED (can happen at most stages)")
	t.Log("")
	t.Log("Invalid transitions being tested:")
	t.Log("  ❌ REQUESTED → IN_PROGRESS")
	t.Log("  ❌ REQUESTED → COMPLETED")
	t.Log("  ❌ MATCHED → REQUESTED")
	t.Log("  ❌ COMPLETED → CANCELLED")
	t.Log("  ❌ CANCELLED → MATCHED")
	t.Log("  ❌ IN_PROGRESS → MATCHED")
	t.Log("  ❌ START before MATCHED")
	t.Log("  ❌ COMPLETE before START")
	t.Log("  ❌ ARRIVED without EN_ROUTE")
}
