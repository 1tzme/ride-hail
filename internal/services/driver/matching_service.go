package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/group"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

type MatchingService struct {
	db             *pgxpool.Pool
	queries        *sqlc.Queries
	consumer       *amqp091.Connection
	publisher      *mq.Publisher
	wsReadCh       <-chan ws.ReadFromWs
	wsWriteCh      chan ws.WriteToWs
	wg             sync.WaitGroup
	closed         atomic.Bool
	mu             sync.Mutex
	offeredDrivers map[string]bool
	auth           *auth.AuthService
}

func NewMatchingService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher, consumer *amqp091.Connection, authService *auth.AuthService) *MatchingService {
	return &MatchingService{
		db:             db,
		queries:        queries,
		publisher:      publisher,
		consumer:       consumer,
		auth:           authService,
		wsWriteCh:      make(chan ws.WriteToWs),
		closed:         atomic.Bool{},
		offeredDrivers: make(map[string]bool),
	}
}

func (s *MatchingService) WithWsReqCh(ch <-chan ws.ReadFromWs) {
	s.wsReadCh = ch
}

func (s *MatchingService) WriteChannel() chan ws.WriteToWs {
	return s.wsWriteCh
}

func (s *MatchingService) Start(ctx context.Context) error {
	g, gCtx := group.WithContext(ctx)
	g.Go(func() error {
		return s.listenRabbitMQ(gCtx)
	})
	g.Go(func() error {
		return s.listenWs(gCtx)
	})
	return g.Wait()
}

func (s *MatchingService) listenRabbitMQ(ctx context.Context) error {
	ch, err := s.consumer.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}

	msgs, err := ch.Consume("ride_requests", "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	workers := make(chan amqp091.Delivery, 100)

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for msg := range workers {
				if err := s.handleRideRequest(ctx, msg); err != nil {
					slog.Error("failed to handle ride request", slog.String("error", err.Error()), slog.String("ride_id", string(msg.Body)))
					_ = msg.Nack(false, true)
					continue
				}
				_ = msg.Ack(false)
			}
		}()
	}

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

func (s *MatchingService) listenWs(ctx context.Context) error {
	if s.wsReadCh == nil {
		return errors.New("ws read channel not configured")
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-s.wsReadCh:
			if !ok {
				return nil
			}
			if err := s.handleWsRequest(ctx, msg); err != nil {
				slog.Error("failed to handle ws request", slog.String("error", err.Error()))
			}
		}
	}
}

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

	nearbyDrivers, err := s.queries.FindNearbyDrivers(ctx, sqlc.FindNearbyDriversParams{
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

func (s *MatchingService) handleWsRequest(ctx context.Context, msg ws.ReadFromWs) error {
	var envelope wsEnvelope
	if err := json.Unmarshal(msg.Payload, &envelope); err != nil {
		return err
	}

	switch envelope.Type {
	case "ride_response":
		var resp rideResponsePayload
		if err := json.Unmarshal(msg.Payload, &resp); err != nil {
			return err
		}
		if resp.RideID == "" {
			return errors.New("ride_id is required")
		}
		if resp.Accepted {
			return s.Accept(ctx, msg.ProducerID.String(), resp.RideID)
		}
		err := s.Reject(ctx, msg.ProducerID.String(), resp.RideID)
		if err != nil {
			return err
		}

		s.mu.Lock()
		delete(s.offeredDrivers, msg.ProducerID.String())
		s.mu.Unlock()

		return nil
	case "auth":
		var authPayload struct {
			Token string `json:"token"`
		}

		if err := json.Unmarshal(msg.Payload, &authPayload); err != nil {
			return err
		}

		if authPayload.Token == "" {
			return errors.New("auth token is required")
		}
		_, err := s.auth.ParseToken(authPayload.Token)
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case s.wsWriteCh <- ws.WriteToWs{
			Payload:    ws.AuthMessage,
			ConsumerID: msg.ProducerID,
		}:
		}

	default:
		return fmt.Errorf("unsupported ws message type: %s", envelope.Type)
	}
	return nil
}

func (s *MatchingService) Accept(ctx context.Context, driverID, rideID string) error {
	driverUUID, err := uuid.FromString(driverID)
	if err != nil {
		return err
	}
	rideUUID, err := uuid.FromString(rideID)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin(ctx)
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

	qtx := s.queries.WithTx(tx)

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

	if err = UpdateDriverStatus(ctx, qtx, driverUUID, core.DriverStatusEnRoute); err != nil {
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
			Lat: NumericToFloat(location.Latitude),
			Lng: NumericToFloat(location.Longitude),
		}
	}

	body, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	if err = s.publisher.Publish(ctx, mq.PublishArgs{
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

	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", driverID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        statusBody,
		},
	})
}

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

	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.response.%s", rideID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	})
}

type wsEnvelope struct {
	Type string `json:"type"`
}

type rideRequestPayload struct {
	RideID                   string              `json:"ride_id"`
	RideNumber               string              `json:"ride_number"`
	PickupLocation           rideRequestLocation `json:"pickup_location"`
	DestinationLocation      rideRequestLocation `json:"destination_location"`
	RideType                 string              `json:"ride_type"`
	EstimatedFare            float64             `json:"estimated_fare"`
	EstimatedDurationMinutes int                 `json:"estimated_duration_minutes"`
	MaxDistanceKm            float64             `json:"max_distance_km"`
	TimeoutSeconds           int                 `json:"timeout_seconds"`
	CorrelationID            string              `json:"correlation_id"`
}

type rideRequestLocation struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address"`
}

type rideOfferPayload struct {
	Type                     string            `json:"type"`
	OfferID                  string            `json:"offer_id"`
	RideID                   string            `json:"ride_id"`
	RideNumber               string            `json:"ride_number"`
	PickupLocation           rideOfferLocation `json:"pickup_location"`
	DestinationLocation      rideOfferLocation `json:"destination_location"`
	EstimatedFare            float64           `json:"estimated_fare"`
	DistanceToPickupKm       float64           `json:"distance_to_pickup_km"`
	EstimatedRideDurationMin int               `json:"estimated_ride_duration_minutes"`
	ExpiresAt                time.Time         `json:"expires_at"`
}

type rideOfferLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
}

type rideResponsePayload struct {
	Type     string `json:"type"`
	RideID   string `json:"ride_id"`
	Accepted bool   `json:"accepted"`
}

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

type driverStatusPayload struct {
	DriverID  string    `json:"driver_id"`
	Status    string    `json:"status"`
	RideID    string    `json:"ride_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func NumericToFloat(n pgtype.Numeric) float64 {
	floatVal, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return floatVal.Float64
}
