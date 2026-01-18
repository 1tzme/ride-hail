package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/group"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

type RideEventConsumer struct {
	db         *pgxpool.Pool
	queries    *sqlc.Queries
	consumer   *amqp091.Connection
	wsWriteCh  chan ws.WriteToWs
	readFromWs <-chan ws.ReadFromWs
	auth       *auth.AuthService

	wg     sync.WaitGroup
	closed atomic.Bool
}

func NewRideEventConsumer(db *pgxpool.Pool, queries *sqlc.Queries, consumer *amqp091.Connection) *RideEventConsumer {
	return &RideEventConsumer{
		db:        db,
		queries:   queries,
		consumer:  consumer,
		wsWriteCh: make(chan ws.WriteToWs),
		closed:    atomic.Bool{},
	}
}

func (s *RideEventConsumer) WriteChannel() chan ws.WriteToWs {
	return s.wsWriteCh
}

func (s *RideEventConsumer) SetReadChannel(ch <-chan ws.ReadFromWs) {
	s.readFromWs = ch
}

func (s *RideEventConsumer) SetAuthService(authService *auth.AuthService) {
	s.auth = authService
}

func (s *RideEventConsumer) Start(ctx context.Context) error {
	g, gCtx := group.WithContext(ctx)

	// Start driver responses consumer
	g.Go(func() error {
		return s.listenDriverResponses(gCtx)
	})

	// Start location updates consumer
	g.Go(func() error {
		return s.listenLocationUpdates(gCtx)
	})
	g.Go(func() error {
		s.listenWs(gCtx)
		return nil
	})

	return g.Wait()
}

func (s *RideEventConsumer) listenDriverResponses(ctx context.Context) error {
	ch, err := s.consumer.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel for driver_responses: %w", err)
	}
	defer ch.Close()

	// Set QoS
	if err := ch.Qos(10, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := ch.Consume("driver_responses", "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to consume from driver_responses: %w", err)
	}

	workers := make(chan amqp091.Delivery, 100)

	var wg sync.WaitGroup

	// Spawn 10 workers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range workers {
				if err := s.handleDriverResponse(ctx, msg); err != nil {
					slog.Error("failed to handle driver response",
						slog.Int("worker_id", workerID),
						slog.String("error", err.Error()))
					_ = msg.Nack(false, true)
					continue
				}
				_ = msg.Ack(false)
			}
		}(i)
	}

	slog.Info("Started consuming from driver_responses queue")

	for {
		select {
		case <-ctx.Done():
			close(workers)
			wg.Wait()
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				close(workers)
				wg.Wait()
				return nil
			}
			workers <- msg
		}
	}
}

func (s *RideEventConsumer) listenLocationUpdates(ctx context.Context) error {
	ch, err := s.consumer.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel for location_updates: %w", err)
	}
	defer ch.Close()

	// Set QoS
	if err := ch.Qos(20, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := ch.Consume("location_updates_ride", "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to consume from location_updates_ride: %w", err)
	}

	workers := make(chan amqp091.Delivery, 200)

	var wg sync.WaitGroup

	// Spawn 15 workers for high-frequency location updates
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range workers {
				if err := s.handleLocationUpdate(ctx, msg); err != nil {
					slog.Error("failed to handle location update",
						slog.Int("worker_id", workerID),
						slog.String("error", err.Error()))
					_ = msg.Nack(false, true)
					continue
				}
				_ = msg.Ack(false)
			}
		}(i)
	}

	slog.Info("Started consuming from location_updates_ride queue")

	for {
		select {
		case <-ctx.Done():
			close(workers)
			wg.Wait()
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				close(workers)
				wg.Wait()
				return nil
			}
			workers <- msg
		}
	}
}

func (s *RideEventConsumer) handleDriverResponse(ctx context.Context, msg amqp091.Delivery) error {
	var resp driverResponsePayload
	if err := json.Unmarshal(msg.Body, &resp); err != nil {
		return fmt.Errorf("failed to unmarshal driver response: %w", err)
	}

	rideID, err := uuid.FromString(resp.RideID)
	if err != nil {
		return fmt.Errorf("invalid ride_id: %w", err)
	}

	if !resp.Accepted {
		// Driver rejected - log and continue (matching service will try next driver)
		slog.Info("Driver rejected ride",
			slog.String("ride_id", resp.RideID),
			slog.String("driver_id", resp.DriverID))
		return nil
	}

	// Driver accepted - update ride and notify passenger
	ride, err := s.queries.GetRideByID(ctx, rideID)
	if err != nil {
		return fmt.Errorf("failed to get ride: %w", err)
	}

	// TODO: Get driver info for richer notification
	// In production, add a proper query: -- name: GetDriverByID :one
	// For now, just send basic notification

	// Build passenger notification with available data
	notification := passengerNotification{
		Type:       "ride_status_update",
		RideID:     resp.RideID,
		RideNumber: ride.RideNumber,
		Status:     core.RideStatusMatched.String(),
		Message:    "Driver has been matched and is on the way",
	}

	if resp.DriverLocation != nil {
		notification.DriverLocation = &locationPayload{
			Lat: resp.DriverLocation.Lat,
			Lng: resp.DriverLocation.Lng,
		}
	}

	payload, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal notification: %w", err)
	}

	// Send to passenger via WebSocket
	s.wsWriteCh <- ws.WriteToWs{
		Payload:    payload,
		ConsumerID: ride.PassengerID,
	}

	slog.Info("Sent driver match notification to passenger",
		slog.String("ride_id", resp.RideID),
		slog.String("driver_id", resp.DriverID),
		slog.String("passenger_id", ride.PassengerID.String()))

	return nil
}

func (s *RideEventConsumer) handleLocationUpdate(ctx context.Context, msg amqp091.Delivery) error {
	var loc locationUpdatePayload
	if err := json.Unmarshal(msg.Body, &loc); err != nil {
		return fmt.Errorf("failed to unmarshal location update: %w", err)
	}

	// If no ride_id, ignore (driver is just online but not on a ride)
	if loc.RideID == "" {
		return nil
	}

	rideID, err := uuid.FromString(loc.RideID)
	if err != nil {
		return fmt.Errorf("invalid ride_id: %w", err)
	}

	// Get ride to find passenger
	ride, err := s.queries.GetRideByID(ctx, rideID)
	if err != nil {
		return fmt.Errorf("failed to get ride: %w", err)
	}

	// Only forward location if ride is active
	if ride.Status == nil {
		return nil
	}
	// Status is already a string, so we can use it directly
	if *ride.Status != core.RideStatusMatched.String() &&
		*ride.Status != core.RideStatusEnRoute.String() &&
		*ride.Status != core.RideStatusArrived.String() &&
		*ride.Status != core.RideStatusInProgress.String() {
		return nil
	}

	// Calculate ETA if we have pickup location
	// For now, skip ETA calculation - would need a GetCoordinateByID query
	// In production, add: -- name: GetCoordinateByID :one
	// SELECT * FROM coordinates WHERE id = $1;

	// Build location update for passenger
	notification := passengerLocationUpdate{
		Type:   "driver_location_update",
		RideID: loc.RideID,
		DriverLocation: locationPayload{
			Lat: loc.Location.Lat,
			Lng: loc.Location.Lng,
		},
		SpeedKmh:       loc.SpeedKmh,
		HeadingDegrees: loc.HeadingDegrees,
	}

	payload, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("failed to marshal location update: %w", err)
	}

	// Send to passenger via WebSocket
	s.wsWriteCh <- ws.WriteToWs{
		Payload:    payload,
		ConsumerID: ride.PassengerID,
	}

	return nil
}

// Helper function to calculate distance between two coordinates (Haversine formula)
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0 // km

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)
	deltaLat := (lat2 - lat1) * (math.Pi / 180.0)
	deltaLon := (lon2 - lon1) * (math.Pi / 180.0)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func numericToFloat(n pgtype.Numeric) float64 {
	floatVal, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return floatVal.Float64
}

// Payload types for incoming messages
type driverResponsePayload struct {
	RideID         string                 `json:"ride_id"`
	DriverID       string                 `json:"driver_id"`
	Accepted       bool                   `json:"accepted"`
	DriverLocation *driverLocationPayload `json:"driver_location,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

type driverLocationPayload struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type locationUpdatePayload struct {
	DriverID       string          `json:"driver_id"`
	RideID         string          `json:"ride_id,omitempty"`
	Location       locationPayload `json:"location"`
	SpeedKmh       float64         `json:"speed_kmh"`
	HeadingDegrees float64         `json:"heading_degrees"`
	Timestamp      time.Time       `json:"timestamp"`
}

type locationPayload struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Payload types for outgoing WebSocket messages
type passengerNotification struct {
	Type           string           `json:"type"`
	RideID         string           `json:"ride_id"`
	RideNumber     string           `json:"ride_number"`
	Status         string           `json:"status"`
	DriverInfo     *driverInfo      `json:"driver_info,omitempty"`
	DriverLocation *locationPayload `json:"driver_location,omitempty"`
	Message        string           `json:"message,omitempty"`
}

type driverInfo struct {
	DriverID string      `json:"driver_id"`
	Name     string      `json:"name"`
	Rating   float64     `json:"rating"`
	Vehicle  vehicleInfo `json:"vehicle"`
}

type vehicleInfo struct {
	Make  string `json:"make"`
	Model string `json:"model"`
	Color string `json:"color"`
	Plate string `json:"plate"`
}

type passengerLocationUpdate struct {
	Type               string          `json:"type"`
	RideID             string          `json:"ride_id"`
	DriverLocation     locationPayload `json:"driver_location"`
	SpeedKmh           float64         `json:"speed_kmh,omitempty"`
	HeadingDegrees     float64         `json:"heading_degrees,omitempty"`
	EstimatedArrival   *time.Time      `json:"estimated_arrival,omitempty"`
	DistanceToPickupKm *float64        `json:"distance_to_pickup_km,omitempty"`
}

func (s *RideEventConsumer) listenWs(ctx context.Context) {
	if s.readFromWs == nil {
		slog.Error("set readFromWs channel")
		return
	}
	for {
		select {
		case <-ctx.Done():
			slog.Info("stopping RideService WS message listener")
			return
		case msg, ok := <-s.readFromWs:
			if !ok {
				slog.Info("readFromWs channel closed; stopping listener")
				return
			}
			slog.Debug("RideService received WS message", "producer_id", msg.ProducerID.String(), "payload", string(msg.Payload))
			if err := s.handleWsMessage(ctx, msg); err != nil {
				slog.Error("failed to handle WS message", "error", err.Error())
			}

		}
	}
}

func (s *RideEventConsumer) handleWsMessage(ctx context.Context, msg ws.ReadFromWs) error {
	var auth struct {
		Type  string `json:"type"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(msg.Payload, &auth); err != nil {
		return fmt.Errorf("invalid WS message format: %w", err)
	}
	if auth.Type != "auth" {
		return fmt.Errorf("unsupported WS message type: %s", auth.Type)
	}

	_, err := s.auth.ParseToken(auth.Token)
	if err != nil {
		return fmt.Errorf("invalid auth token: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.wsWriteCh <- ws.WriteToWs{
		Payload:    ws.AuthMessage,
		ConsumerID: msg.ProducerID,
	}:
	}
	return nil
}
