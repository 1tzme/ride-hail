package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ride-hail/internal/shared/core"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"

	"github.com/rabbitmq/amqp091-go"
)

// Accept handles driver accepting a ride offer
func (s *MatchingService) Accept(ctx context.Context, driverID, rideID string) error {
	driverUUID, err := uuid.FromString(driverID)
	if err != nil {
		return err
	}
	rideUUID, err := uuid.FromString(rideID)
	if err != nil {
		return err
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	qtx := s.Queries.WithTx(tx)

	// Atomically update ride - only succeeds if driver_id is NULL and status is valid
	rowsAffected, err := qtx.UpdateRideMatched(ctx, sqlc.UpdateRideMatchedParams{
		DriverID: driverUUID,
		ID:       rideUUID,
	})
	if err != nil {
		return err
	}

	// If no rows affected, another driver already accepted or ride is cancelled
	if rowsAffected == 0 {
		return fmt.Errorf("ride %s is no longer available (already matched or cancelled)", rideID)
	}

	if err = qtx.UpdateDriverStatus(ctx, sqlc.UpdateDriverStatusParams{
		Status: core.DriverStatusEnRoute.String(),
		ID:     driverUUID,
	}); err != nil {
		return err
	}

	resp := driverResponsePayload{
		RideID:    rideID,
		DriverID:  driverID,
		Accepted:  true,
		Timestamp: time.Now().UTC(),
	}

	location, locErr := qtx.GetDriverCurrentLocation(ctx, driverUUID)
	if locErr == nil {
		resp.DriverLocation = &driverLocationPayload{
			Lat: sqlc.NumericToFloat(location.Latitude),
			Lng: sqlc.NumericToFloat(location.Longitude),
		}
	}

	body, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	if err = s.Publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.response.%s", rideID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	}); err != nil {
		return err
	}

	statusEvent := driverStatusPayload{
		DriverID:  driverID,
		Status:    core.DriverStatusEnRoute.String(),
		RideID:    rideID,
		Timestamp: time.Now().UTC(),
	}
	statusBody, err := json.Marshal(statusEvent)
	if err != nil {
		return err
	}

	return s.Publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", driverID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        statusBody,
		},
	})
}

// Reject handles driver rejecting a ride offer
func (s *MatchingService) Reject(ctx context.Context, driverID, rideID string) error {
	_, err := uuid.FromString(driverID)
	if err != nil {
		return err
	}
	if _, err = uuid.FromString(rideID); err != nil {
		return err
	}

	resp := driverResponsePayload{
		RideID:    rideID,
		DriverID:  driverID,
		Accepted:  false,
		Timestamp: time.Now().UTC(),
	}
	body, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	return s.Publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.response.%s", rideID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	})
}

// handleRideRequest processes a ride request from RabbitMQ and sends offers to nearby drivers
func (s *MatchingService) handleRideRequest(ctx context.Context, msg amqp091.Delivery) error {
	var req rideRequestPayload
	if err := json.Unmarshal(msg.Body, &req); err != nil {
		return err
	}
	if req.RideID == "" {
		return errors.New("ride_id is required")
	}

	if req.MaxDistanceKm <= 0 {
		req.MaxDistanceKm = 5
	}
	if req.TimeoutSeconds <= 0 {
		req.TimeoutSeconds = 30
	}

	vehicleType := req.RideType
	if vehicleType == "" {
		return errors.New("ride_type is required")
	}

	nearbyDrivers, err := s.Queries.FindNearbyDrivers(ctx, sqlc.FindNearbyDriversParams{
		StMakepoint:         req.PickupLocation.Lng,
		StMakepoint_2:       req.PickupLocation.Lat,
		VehicleType:         &vehicleType,
		QwepgCatalognumeric: 100000,
		Limit:               10,
	})

	slog.Debug("Nearby drivers found", slog.String("ride_id", req.RideID), slog.Int("count", len(nearbyDrivers)))
	if err != nil {
		return err
	}

	for _, driver := range nearbyDrivers {
		s.mu.Lock()
		if s.offeredDrivers[driver.ID.String()] {
			s.mu.Unlock()
			continue
		}
		s.offeredDrivers[driver.ID.String()] = true
		s.mu.Unlock()

		offerID := uuid.New().String()
		expiresAt := time.Now().UTC().Add(time.Duration(req.TimeoutSeconds) * time.Second)
		distanceKm := float64(driver.DistanceKm)

		offer := rideOfferPayload{
			Type:       "ride_offer",
			OfferID:    offerID,
			RideID:     req.RideID,
			RideNumber: req.RideNumber,
			PickupLocation: rideOfferLocation{
				Latitude:  req.PickupLocation.Lat,
				Longitude: req.PickupLocation.Lng,
				Address:   req.PickupLocation.Address,
			},
			DestinationLocation: rideOfferLocation{
				Latitude:  req.DestinationLocation.Lat,
				Longitude: req.DestinationLocation.Lng,
				Address:   req.DestinationLocation.Address,
			},
			EstimatedFare:            req.EstimatedFare,
			DistanceToPickupKm:       distanceKm,
			EstimatedRideDurationMin: req.EstimatedDurationMinutes,
			ExpiresAt:                expiresAt,
		}

		payload, err := json.Marshal(offer)
		if err != nil {
			return err
		}

		s.wsWriteCh <- ws.WriteToWs{
			Payload:    payload,
			ConsumerID: driver.ID,
		}
	}
	return nil
}
