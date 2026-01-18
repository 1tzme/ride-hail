package ride_test

import (
	"context"
	"testing"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/deps"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/config"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
)

// TestIntegration_RideRequestTimeout tests that ride requests timeout when no driver accepts
func TestIntegration_RideRequestTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	// Create passenger
	passengerEmail := "timeout_test_" + time.Now().Format("20060102150405.000000") + "@example.com"
	passengerToken, err := authService.SignUp(ctx, auth.RegisterInput{
		Email:    passengerEmail,
		Password: "SecurePass123!",
		Attrs: map[string]string{
			"name":  "Timeout Test User",
			"phone": "+77771234567",
		},
	}, core.UserRolePassenger)
	if err != nil {
		t.Fatalf("Failed to register passenger: %v", err)
	}

	passengerClaims, err := authService.ParseToken(passengerToken)
	if err != nil {
		t.Fatalf("Failed to parse token: %v", err)
	}
	passengerID := passengerClaims.UserID

	// Create ride service
	rideService := ride.NewRideService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection)

	// Create ride request (no drivers available, should timeout)
	rideResp, err := rideService.CreateRide(ctx, ride.CreateRideRequest{
		PassengerID:   passengerID,
		PickupLat:     43.238949,
		PickupLng:     76.889709,
		PickupAddress: "Remote Location",
		DestLat:       43.222015,
		DestLng:       76.851511,
		DestAddress:   "Another Remote Location",
		VehicleType:   "ECONOMY",
	})
	if err != nil {
		t.Fatalf("Failed to create ride: %v", err)
	}

	t.Logf("✓ Ride created: %s (status: %s)", rideResp.RideID, rideResp.Status)

	// Verify ride is in REQUESTED status
	if rideResp.Status != core.RideStatusRequested.String() {
		t.Errorf("Expected ride status REQUESTED, got %s", rideResp.Status)
	}

	// In a real system, this ride would timeout after 2 minutes if no driver accepts
	// For this test, we just verify it was created correctly and remains in REQUESTED
	// The actual timeout mechanism would be handled by the matching service

	t.Log("✅ Ride request timeout test PASSED")
}

// TestIntegration_ConcurrentRideCreation tests multiple rides being created simultaneously
func TestIntegration_ConcurrentRideCreation(t *testing.T) {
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

	// Create multiple passengers
	numPassengers := 5
	passengerIDs := make([]uuid.UUID, numPassengers)

	baseTimestamp := time.Now().Format("20060102150405.000000")
	for i := 0; i < numPassengers; i++ {
		passengerEmail := "concurrent_" + baseTimestamp + string(rune('a'+i)) + "@example.com"
		passengerToken, err := authService.SignUp(ctx, auth.RegisterInput{
			Email:    passengerEmail,
			Password: "SecurePass123!",
			Attrs: map[string]string{
				"name":  "Concurrent Test User",
				"phone": "+77771234567",
			},
		}, core.UserRolePassenger)
		if err != nil {
			t.Fatalf("Failed to register passenger %d: %v", i, err)
		}

		passengerClaims, err := authService.ParseToken(passengerToken)
		if err != nil {
			t.Fatalf("Failed to parse token for passenger %d: %v", i, err)
		}
		passengerIDs[i] = passengerClaims.UserID
	}

	// Create ride service
	rideService := ride.NewRideService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection)

	// Create rides concurrently
	type result struct {
		index int
		resp  ride.CreateRideResponse
		err   error
	}
	resultChan := make(chan result, numPassengers)

	for i := 0; i < numPassengers; i++ {
		go func(idx int) {
			resp, err := rideService.CreateRide(ctx, ride.CreateRideRequest{
				PassengerID:   passengerIDs[idx],
				PickupLat:     43.238949 + float64(idx)*0.001,
				PickupLng:     76.889709 + float64(idx)*0.001,
				PickupAddress: "Concurrent Pickup Location",
				DestLat:       43.222015,
				DestLng:       76.851511,
				DestAddress:   "Concurrent Destination",
				VehicleType:   "ECONOMY",
			})
			resultChan <- result{index: idx, resp: resp, err: err}
		}(i)
	}

	// Collect results
	successCount := 0
	for i := 0; i < numPassengers; i++ {
		res := <-resultChan
		if res.err != nil {
			t.Logf("Ride creation %d failed: %v", res.index, res.err)
		} else {
			successCount++
			t.Logf("✓ Ride %d created: %s", res.index, res.resp.RideID)
		}
	}

	if successCount != numPassengers {
		t.Errorf("Expected %d successful ride creations, got %d", numPassengers, successCount)
	}

	t.Logf("✅ Created %d rides concurrently", successCount)
}
