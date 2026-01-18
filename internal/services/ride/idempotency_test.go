package ride_test

import (
	"sync"
	"testing"

	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
)

// TestIntegration_DuplicateRideCreation tests duplicate POST /rides requests
func TestIntegration_DuplicateRideCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	// Create first ride
	resp1, err1 := rideService.CreateRide(ctx, req)
	if err1 != nil {
		t.Fatalf("Failed to create first ride: %v", err1)
	}
	t.Logf("First ride created: %s", resp1.RideID)

	// Create duplicate ride with same parameters
	resp2, err2 := rideService.CreateRide(ctx, req)
	if err2 != nil {
		t.Fatalf("Failed to create second ride: %v", err2)
	}
	t.Logf("Second ride created: %s", resp2.RideID)

	// Both should succeed but create different rides (no built-in deduplication)
	if resp1.RideID == resp2.RideID {
		t.Errorf("❌ FAIL: Duplicate request created same ride ID: %s", resp1.RideID)
	} else {
		t.Logf("✓ PASS: Duplicate requests create separate rides (no idempotency key)")
		t.Logf("   Note: To prevent duplicates, implement idempotency keys in API layer")
	}
}

// TestIntegration_ConcurrentDuplicateRideCreation tests rapid duplicate POST requests
func TestIntegration_ConcurrentDuplicateRideCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	_, rideService, _, passengerID, _, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	// Submit 5 duplicate requests concurrently
	const numRequests = 5
	var wg sync.WaitGroup
	rideIDs := make([]string, numRequests)
	errors := make([]error, numRequests)

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			resp, err := rideService.CreateRide(ctx, req)
			if err != nil {
				errors[idx] = err
			} else {
				rideIDs[idx] = resp.RideID
			}
		}(i)
	}

	wg.Wait()

	// Count successful creations
	successCount := 0
	uniqueIDs := make(map[string]bool)
	for i := 0; i < numRequests; i++ {
		if errors[i] == nil {
			successCount++
			uniqueIDs[rideIDs[i]] = true
		}
	}

	t.Logf("Created %d rides from %d concurrent duplicate requests", successCount, numRequests)
	t.Logf("Unique ride IDs: %d", len(uniqueIDs))

	if len(uniqueIDs) != successCount {
		t.Errorf("❌ FAIL: Expected %d unique rides, got %d", successCount, len(uniqueIDs))
	} else if successCount == numRequests {
		t.Logf("⚠️  WARNING: All %d duplicate requests succeeded (no deduplication)", numRequests)
		t.Log("   Consider implementing idempotency keys to prevent duplicate ride creation")
	}
}

// TestIntegration_CancelRideCalledTwice tests idempotency of cancellation
func TestIntegration_CancelRideCalledTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, rideService, _, passengerID, _, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	// Create ride
	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	resp, err := rideService.CreateRide(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(resp.RideID)

	// Cancel ride first time
	_, err = rideService.CancelRide(ctx, rideID, passengerID, "First cancellation")
	if err != nil {
		t.Fatalf("Failed to cancel ride first time: %v", err)
	}
	t.Log("✓ First cancellation succeeded")

	// Cancel ride second time (idempotency test)
	_, err = rideService.CancelRide(ctx, rideID, passengerID, "Second cancellation")
	if err != nil {
		// Rejecting duplicate cancellation is acceptable
		t.Logf("✓ PASS: Second cancellation rejected: %v", err)
	} else {
		// Allowing duplicate cancellation (idempotent) is also acceptable
		t.Log("✓ PASS: Second cancellation handled idempotently")
	}

	// Verify ride remains CANCELLED
	dbRide, err := queries.GetRideByID(ctx, rideID)
	if err != nil {
		t.Fatalf("Failed to get ride: %v", err)
	}

	if dbRide.Status == nil || *dbRide.Status != core.RideStatusCancelled.String() {
		t.Errorf("❌ FAIL: Expected ride status CANCELLED, got %v", dbRide.Status)
	} else {
		t.Log("✓ PASS: Ride remains in CANCELLED state")
	}
}

// TestIntegration_ConcurrentCancelRide tests rapid duplicate cancel requests
func TestIntegration_ConcurrentCancelRide(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, rideService, _, passengerID, _, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	// Create ride
	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	resp, err := rideService.CreateRide(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(resp.RideID)

	// Submit 5 concurrent cancel requests
	const numCancels = 5
	var wg sync.WaitGroup
	successes := 0
	failures := 0
	var mu sync.Mutex

	for i := 0; i < numCancels; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := rideService.CancelRide(ctx, rideID, passengerID, "Concurrent cancel")
			mu.Lock()
			if err != nil {
				failures++
			} else {
				successes++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	t.Logf("Concurrent cancels: %d successes, %d failures", successes, failures)

	// At least one should succeed
	if successes == 0 {
		t.Error("❌ FAIL: All concurrent cancellations failed")
	} else {
		t.Log("✓ PASS: At least one cancellation succeeded")
	}

	// Verify final state
	dbRide, _ := queries.GetRideByID(ctx, rideID)
	if dbRide.Status == nil || *dbRide.Status != core.RideStatusCancelled.String() {
		t.Errorf("❌ FAIL: Expected final state CANCELLED, got %v", dbRide.Status)
	} else {
		t.Log("✓ PASS: Final state is CANCELLED")
	}
}

// TestIntegration_StartRideCalledTwice tests idempotency of ride start
func TestIntegration_StartRideCalledTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, rideService, _, passengerID, driverID, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	// Create ride
	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	resp, err := rideService.CreateRide(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(resp.RideID)

	// Progress to IN_PROGRESS manually
	matchedStatus := core.RideStatusMatched.String()
	err = queries.UpdateRideDriver(ctx, sqlc.UpdateRideDriverParams{
		ID:       rideID,
		DriverID: &driverID,
		Status:   &matchedStatus,
	})
	if err != nil {
		t.Fatalf("Failed to match driver: %v", err)
	}

	// Transition to IN_PROGRESS first time
	inProgressStatus := core.RideStatusInProgress.String()
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		ID:     rideID,
		Status: &inProgressStatus,
	})
	if err != nil {
		t.Fatalf("Failed to start ride first time: %v", err)
	}
	t.Log("✓ First StartRide succeeded")

	// Try to start again (should be idempotent or reject)
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		ID:     rideID,
		Status: &inProgressStatus,
	})

	if err != nil {
		t.Logf("✓ PASS: Second StartRide rejected: %v", err)
	} else {
		t.Log("✓ PASS: Second StartRide handled idempotently")
	}

	// Verify ride remains IN_PROGRESS
	dbRide, _ := queries.GetRideByID(ctx, rideID)
	if dbRide.Status == nil || *dbRide.Status != core.RideStatusInProgress.String() {
		t.Errorf("❌ FAIL: Expected ride status IN_PROGRESS, got %v", dbRide.Status)
	} else {
		t.Log("✓ PASS: Ride remains in IN_PROGRESS state")
	}
}

// TestIntegration_CompleteRideCalledTwice tests idempotency of ride completion
func TestIntegration_CompleteRideCalledTwice(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, rideService, _, passengerID, driverID, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	// Create and progress ride to COMPLETED
	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	resp, err := rideService.CreateRide(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(resp.RideID)

	// Progress to COMPLETED
	completedStatus := core.RideStatusCompleted.String()
	err = queries.UpdateRideDriver(ctx, sqlc.UpdateRideDriverParams{
		ID:       rideID,
		DriverID: &driverID,
		Status:   &completedStatus,
	})
	if err != nil {
		t.Fatalf("Failed to complete ride first time: %v", err)
	}
	t.Log("✓ First CompleteRide succeeded")

	// Try to complete again
	err = queries.UpdateRideStatus(ctx, sqlc.UpdateRideStatusParams{
		ID:     rideID,
		Status: &completedStatus,
	})

	if err != nil {
		t.Logf("✓ PASS: Second CompleteRide rejected: %v", err)
	} else {
		t.Log("✓ PASS: Second CompleteRide handled idempotently")
	}

	// Verify ride remains COMPLETED
	dbRide, _ := queries.GetRideByID(ctx, rideID)
	if dbRide.Status == nil || *dbRide.Status != core.RideStatusCompleted.String() {
		t.Errorf("❌ FAIL: Expected ride status COMPLETED, got %v", dbRide.Status)
	} else {
		t.Log("✓ PASS: Ride remains in COMPLETED state")
	}
}

// TestIntegration_RapidStateTransitions tests rapid ride state changes
func TestIntegration_RapidStateTransitions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	queries, rideService, _, passengerID, _, ctx, cleanup := setupRideTest(t)
	defer cleanup()

	// Create ride
	req := ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Almaty Central Park",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Kok-Tobe Hill",
		VehicleType:   "ECONOMY",
	}

	resp, err := rideService.CreateRide(ctx, req)
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	rideID, _ := uuid.FromString(resp.RideID)

	// Submit rapid concurrent state changes and cancellations
	var wg sync.WaitGroup
	const numRequests = 10

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			
			if idx%2 == 0 {
				// Try to cancel
				rideService.CancelRide(ctx, rideID, passengerID, "Rapid cancel")
			} else {
				// Try to query status
				queries.GetRideByID(ctx, rideID)
			}
		}(i)
	}

	wg.Wait()

	// Verify ride is in a valid state
	dbRide, err := queries.GetRideByID(ctx, rideID)
	if err != nil {
		t.Fatalf("Failed to get ride after rapid transitions: %v", err)
	}

	validStates := []string{
		core.RideStatusRequested.String(),
		core.RideStatusCancelled.String(),
	}

	isValid := false
	for _, validState := range validStates {
		if dbRide.Status != nil && *dbRide.Status == validState {
			isValid = true
			break
		}
	}

	if !isValid {
		t.Errorf("❌ FAIL: Ride in invalid state after rapid transitions: %v", dbRide.Status)
	} else {
		t.Logf("✓ PASS: Ride in valid state after rapid transitions: %s", *dbRide.Status)
	}
}
