package driver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/repository"
	ride_domain "ride-hail/internal/services/ride/domain"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
)

// Online transitions a driver to online status and creates a new session
func (s *DriverService) Online(ctx context.Context, req domain.OnlineRequest) (sessionID uuid.UUID, err error) {
	_, specErr := s.spec.Online(ctx, req)
	if specErr != nil {
		return uuid.Nil, fmt.Errorf("driver cannot go online: %w", specErr)
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	driverRepo := tx.DriverRepository()
	sessionRepo := tx.DriverSessionRepository()
	locationRepo := tx.DriverLocationRepository()

	// Update driver status to available
	err = driverRepo.UpdateStatus(ctx, req.DriverID, core.DriverStatusAvailable)
	if err != nil {
		return uuid.Nil, err
	}

	// Create driver location
	_, err = locationRepo.Create(ctx, repository.CreateLocationParams{
		DriverID:  req.DriverID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	})
	if err != nil {
		return uuid.Nil, err
	}

	// Create driver session
	session, err := sessionRepo.Create(ctx, req.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	return session.ID, nil
}

// Offline transitions a driver to offline status and ends their session
func (s *DriverService) Offline(ctx context.Context, driverID uuid.UUID) (*domain.OfflineResponse, error) {
	if err := s.spec.Offline(ctx, driverID); err != nil {
		return nil, err
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	driverRepo := tx.DriverRepository()
	sessionRepo := tx.DriverSessionRepository()

	// Get current session
	session, err := sessionRepo.GetCurrent(ctx, driverID)
	if err != nil {
		return nil, err
	}

	// Calculate duration
	endedAt := time.Now()
	durationHours := endedAt.Sub(session.StartedAt).Hours()

	// End session
	endedSession, err := sessionRepo.End(ctx, session.ID, session.TotalRides, session.TotalEarnings)
	if err != nil {
		return nil, err
	}

	// Update driver status to offline
	if err := driverRepo.UpdateStatus(ctx, driverID, core.DriverStatusOffline); err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Build response
	return &domain.OfflineResponse{
		Status:    core.DriverStatusOffline.String(),
		SessionID: endedSession.ID,
		SessionSummary: &domain.SessionSummary{
			DurationHours:  durationHours,
			RidesCompleted: endedSession.TotalRides,
			Earnings:       endedSession.TotalEarnings,
		},
		Message: "You are now offline",
	}, nil
}

// Location updates a driver's current location
func (s *DriverService) Location(ctx context.Context, args domain.LocationUpdateRequest) (id uuid.UUID, err error) {
	if err := s.spec.UpdateLocation(ctx, args); err != nil {
		return uuid.Nil, err
	}

	// Begin transaction
	tx, err := s.txRepo.BeginTx(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	locationRepo := tx.DriverLocationRepository()

	// Move current location to history
	err = locationRepo.MoveToHistory(ctx, args.DriverID)
	if err != nil {
		return uuid.Nil, err
	}

	// Create new location
	location, err := locationRepo.Create(ctx, repository.CreateLocationParams{
		DriverID:  args.DriverID,
		Latitude:  args.Latitude,
		Longitude: args.Longitude,
	})
	if err != nil {
		return uuid.Nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	return location.ID, nil
}

// StartRide handles driver starting a ride
func (s *DriverService) StartRide(ctx context.Context, req domain.StartRideRequest) error {
	rideID, err := uuid.FromString(req.RideID)
	if err != nil {
		return fmt.Errorf("invalid ride_id: %w", err)
	}

	if err := s.spec.StartRide(ctx, req); err != nil {
		return err
	}

	// Use legacy transaction for now since we need to update both driver and ride
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qtx := s.queries.WithTx(tx)

	// Update driver status to busy
	err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusBusy.String(),
		ID:     req.DriverID,
	})
	if err != nil {
		return err
	}

	// Update ride status
	err = qtx.UpdateRideStarted(ctx, rideID)
	if err != nil {
		return err
	}

	// Publish ride started event
	if err := s.publishRideStartedEvent(ctx, rideID, req.DriverID, req.Latitude, req.Longitude); err != nil {
		return err
	}

	// Publish driver status change event
	if err := s.publishDriverStatusChangeEvent(ctx, rideID, req.DriverID, core.DriverStatusAvailable, core.DriverStatusBusy); err != nil {
		return err
	}

	return nil
}

// Complete handles ride completion by driver
func (s *DriverService) Complete(ctx context.Context, req domain.CompleteRideRequest) error {
	if err := s.spec.CompleteRide(ctx, req); err != nil {
		return err
	}

	// Use legacy transaction for now since we need to update both driver and ride
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qtx := s.queries.WithTx(tx)

	// Get ride record to calculate fare
	rideRecord, err := qtx.GetRideByID(ctx, req.RideID)
	if err != nil {
		return err
	}
	if rideRecord.VehicleType == nil {
		return fmt.Errorf("ride vehicle type is missing")
	}

	// Calculate final fare
	fareCalculator := ride_domain.NewFareCalculator()
	finalFare, err := fareCalculator.CalculateFare(
		*rideRecord.VehicleType,
		req.ActualDistanceKm,
		float64(req.ActualDurationMinutes),
		1.0,
	)
	if err != nil {
		return err
	}

	// Complete ride
	err = qtx.UpdateRideCompleted(ctx, sqlc.UpdateRideCompletedParams{
		ID:        req.RideID,
		FinalFare: sqlc.NumericFromFloat(finalFare),
	})
	if err != nil {
		return err
	}

	// Update driver status to available
	if err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusAvailable.String(),
		ID:     req.DriverID,
	}); err != nil {
		return err
	}

	// Calculate driver earnings
	driverEarnings := finalFare * driverEarningsRate
	err = qtx.UpdateDriverStats(ctx, sqlc.UpdateDriverStatsParams{
		ID:            req.DriverID,
		TotalEarnings: sqlc.NumericFromFloat(driverEarnings),
	})
	if err != nil {
		return err
	}

	// Update session earnings if session exists
	session, sessionErr := qtx.GetCurrentDriverSession(ctx, req.DriverID)
	if sessionErr == nil {
		err = qtx.UpdateSessionStats(ctx, sqlc.UpdateSessionStatsParams{
			ID:            session.ID,
			TotalEarnings: sqlc.NumericFromFloat(driverEarnings),
		})
		if err != nil {
			return err
		}
	} else if !errors.Is(sessionErr, pgx.ErrNoRows) {
		return sessionErr
	}

	// Publish ride completed event
	if err := s.publishRideCompletedEvent(ctx, req.RideID, req.DriverID, finalFare); err != nil {
		return err
	}

	// Publish driver status change event
	if err := s.publishDriverStatusChangeEvent(ctx, req.RideID, req.DriverID, core.DriverStatusBusy, core.DriverStatusAvailable); err != nil {
		return err
	}

	return nil
}
