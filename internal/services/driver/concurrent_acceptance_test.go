package driver_test

import (
    "context"
    "sync"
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

// testEnv bundles shared fixtures for acceptance concurrency scenarios.
type testEnv struct {
    ctx        context.Context
    cancel     context.CancelFunc
    queries    *sqlc.Queries
    rideSvc    *ride.RideService
    matchSvc   *driver.MatchingService
    driverSvc  *driver.DriverService
    passenger  uuid.UUID
    cleanupFn  func()
}

// newTestEnv spins up infra, auth, passenger, services for concurrency tests.
func newTestEnv(t *testing.T) testEnv {
    t.Helper()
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
    authSvc := auth.NewAuthService(*queries)
    rideSvc := ride.NewRideService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection)
    driverSvc := driver.NewDriverService(infra.Pool, queries, infra.Publisher)
    matchSvc := driver.NewMatchingService(infra.Pool, queries, infra.Publisher, infra.ListenerConnection, authSvc)

    ts := time.Now().Format("20060102150405.000000")

    // Create passenger
    passengerToken, err := authSvc.SignUp(ctx, auth.RegisterInput{
        Email:    "concurrent_passenger_" + ts + "@example.com",
        Password: "TestPass123!",
        Attrs:    map[string]string{"name": "Concurrent Passenger"},
    }, core.UserRolePassenger)
    if err != nil {
        cancel()
        infra.Pool.Close()
        t.Fatalf("Failed to create passenger: %v", err)
    }
    passengerClaims, _ := authSvc.ParseToken(passengerToken)

    cleanup := func() {
        infra.Pool.Close()
        infra.ListenerConnection.Close()
        cancel()
    }

    return testEnv{
        ctx:       ctx,
        cancel:    cancel,
        queries:   queries,
        rideSvc:   rideSvc,
        matchSvc:  matchSvc,
        driverSvc: driverSvc,
        passenger: passengerClaims.UserID,
        cleanupFn: cleanup,
    }
}

// registerDriver creates and registers a driver with optional initial location.
func registerDriver(t *testing.T, env testEnv, prefix string, lat, lng float64) uuid.UUID {
    t.Helper()
    ts := time.Now().Format("20060102150405.000000")

    authSvc := auth.NewAuthService(*env.queries)

    token, err := authSvc.SignUp(env.ctx, auth.RegisterInput{
        Email:    prefix + ts + "@example.com",
        Password: "SecurePass123!",
        Attrs:    map[string]string{"name": prefix},
    }, core.UserRoleDriver)
    if err != nil {
        t.Fatalf("Failed to sign up driver %s: %v", prefix, err)
    }
    claims, _ := authSvc.ParseToken(token)
    driverID := claims.UserID

    if err := env.driverSvc.RegisterDriver(env.ctx, domain.RegisterDriverInput{
        UserID:        driverID,
        LicenseNumber: "LIC" + ts,
        VehicleType:   "ECONOMY",
        VehicleAttrs:  map[string]any{"vehicle_make": "Toyota", "vehicle_model": "Camry"},
    }); err != nil {
        t.Fatalf("Failed to register driver %s: %v", prefix, err)
    }

    // Go online to set location; ignore errors if already set later.
    _, _ = env.driverSvc.Online(env.ctx, domain.OnlineRequest{
        DriverID:  driverID,
        Latitude:  lat,
        Longitude: lng,
    })

    return driverID
}

// createRide creates a REQUESTED ride for the shared passenger.
func createRide(t *testing.T, env testEnv) uuid.UUID {
    t.Helper()
    rideResp, err := env.rideSvc.CreateRide(env.ctx, ride.CreateRideRequest{
        PassengerID:   env.passenger,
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
    return rideID
}

// twoDriversAcceptSimultaneously asserts only one driver can win the ride.
func twoDriversAcceptSimultaneously(t *testing.T, env testEnv) {
    rideID := createRide(t, env)
    d1 := registerDriver(t, env, "driver_concurrent_1_", 43.2401, 76.8901)
    d2 := registerDriver(t, env, "driver_concurrent_2_", 43.2402, 76.8902)

    start := make(chan struct{})
    var wg sync.WaitGroup
    wg.Add(2)

    results := make(chan error, 2)

    go func() {
        defer wg.Done()
        <-start
        results <- env.matchSvc.Accept(env.ctx, d1.String(), rideID.String())
    }()

    go func() {
        defer wg.Done()
        <-start
        results <- env.matchSvc.Accept(env.ctx, d2.String(), rideID.String())
    }()

    close(start)
    wg.Wait()
    close(results)

    var success, failures int
    for err := range results {
        if err == nil {
            success++
        } else {
            failures++
        }
    }

    if success != 1 || failures != 1 {
        t.Fatalf("Expected exactly one acceptance success and one failure; got success=%d failures=%d", success, failures)
    }
}

// driverAcceptsAfterCancelled ensures acceptance fails once ride is cancelled.
func driverAcceptsAfterCancelled(t *testing.T, env testEnv) {
    rideID := createRide(t, env)
    driverID := registerDriver(t, env, "driver_after_cancel_", 43.24, 76.89)

    // Cancel the ride first
    _, err := env.rideSvc.CancelRide(env.ctx, rideID, env.passenger, "Passenger cancelled")
    if err != nil {
        t.Fatalf("Failed to cancel ride: %v", err)
    }

    if err := env.matchSvc.Accept(env.ctx, driverID.String(), rideID.String()); err == nil {
        t.Fatalf("Driver should NOT be able to accept a cancelled ride")
    }
}

// sameDriverMultipleOffers ensures duplicate accepts from same driver are rejected.
func sameDriverMultipleOffers(t *testing.T, env testEnv) {
    rideID := createRide(t, env)
    driverID := registerDriver(t, env, "driver_dupe_", 43.24, 76.89)

    start := make(chan struct{})
    var wg sync.WaitGroup
    wg.Add(2)
    res := make(chan error, 2)

    go func() {
        defer wg.Done()
        <-start
        res <- env.matchSvc.Accept(env.ctx, driverID.String(), rideID.String())
    }()

    go func() {
        defer wg.Done()
        <-start
        res <- env.matchSvc.Accept(env.ctx, driverID.String(), rideID.String())
    }()

    close(start)
    wg.Wait()
    close(res)

    var success, failures int
    for err := range res {
        if err == nil {
            success++
        } else {
            failures++
        }
    }

    if success != 1 || failures != 1 {
        t.Fatalf("Expected one success and one failure for duplicate accepts; got success=%d failures=%d", success, failures)
    }
}

// passengerCancelsWhileAccepting simulates a cancellation racing with acceptance.
func passengerCancelsWhileAccepting(t *testing.T, env testEnv) {
    rideID := createRide(t, env)
    driverID := registerDriver(t, env, "driver_race_cancel_", 43.24, 76.89)

    start := make(chan struct{})
    done := make(chan struct{})
    var acceptErr error

    go func() {
        <-start
        // small delay lets cancel fire first
        time.Sleep(30 * time.Millisecond)
        acceptErr = env.matchSvc.Accept(env.ctx, driverID.String(), rideID.String())
        close(done)
    }()

    close(start)
    // cancel immediately
    _, cancelErr := env.rideSvc.CancelRide(env.ctx, rideID, env.passenger, "Passenger cancelled mid-accept")
    if cancelErr != nil {
        t.Fatalf("Failed to cancel ride: %v", cancelErr)
    }

    <-done
    if acceptErr == nil {
        t.Fatalf("Driver acceptance should fail when passenger cancels concurrently")
    }
}

func TestIntegration_DriverConcurrentAcceptance(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    env := newTestEnv(t)
    defer env.cleanupFn()

    t.Run("Two drivers accept simultaneously", func(t *testing.T) {
        twoDriversAcceptSimultaneously(t, env)
    })

    t.Run("Driver accepts after ride cancelled", func(t *testing.T) {
        driverAcceptsAfterCancelled(t, env)
    })

    t.Run("Same driver receives multiple offers concurrently", func(t *testing.T) {
        sameDriverMultipleOffers(t, env)
    })

    t.Run("Passenger cancels while driver accepts", func(t *testing.T) {
        passengerCancelsWhileAccepting(t, env)
    })
}