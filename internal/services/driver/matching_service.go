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
	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/specification"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/events"
	"ride-hail/pkg/group"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"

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
	spec           *specification.MatchingSpec
}

func NewMatchingService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *mq.Publisher, consumer *amqp091.Connection, authService *auth.AuthService) *MatchingService {
	spec := specification.NewMatchingSpec(queries)
	return &MatchingService{
		db:             db,
		queries:        queries,
		publisher:      publisher,
		consumer:       consumer,
		auth:           authService,
		spec:           spec,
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
				fmt.Println("Received ride request message")
				if err := s.handleRideRequest(ctx, msg); err != nil {
					slog.Error("failed to handle ride request", slog.String("error", err.Error()), slog.String("ride_id", string(msg.Body)))
					_ = msg.Nack(false, false)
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
	var rideRequestEvent events.RideRequestedEvent
	if err := json.Unmarshal(msg.Body, &rideRequestEvent); err != nil {
		slog.Error("failed to unmarshal ride request event", slog.String("error", err.Error()))
		return err
	}
	nearbyDrivers, err := findNearbyDrivers(ctx, s.queries, rideRequestEvent)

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

		distanceKm := float64(driver.DistanceKm)
		offer := domain.NewRideOffer(rideRequestEvent, distanceKm)

		payload, err := json.Marshal(offer)
		if err != nil {
			return err
		}
		fmt.Println(string(payload))

		s.wsWriteCh <- ws.WriteToWs{
			Payload:    payload,
			ConsumerID: driver.ID,
		}
	}
	return nil
}

func (s *MatchingService) handleWsRequest(ctx context.Context, msg ws.ReadFromWs) error {
	var envelope domain.WsEnvelope
	if err := json.Unmarshal(msg.Payload, &envelope); err != nil {
		return err
	}

	switch envelope.Type {

	case "ride_response":
		var resp domain.DriverResponse
		if err := json.Unmarshal(msg.Payload, &resp); err != nil {
			return err
		}

		if resp.RideID == uuid.Nil {
			return errors.New("ride_id is required")
		}

		if resp.Accepted {
			return s.Accept(ctx, msg.ProducerID.String(), resp.RideID.String())
		}

		err := s.Reject(ctx, msg.ProducerID.String(), resp.RideID.String())
		if err != nil {
			return err
		}

		s.mu.Lock()
		delete(s.offeredDrivers, msg.ProducerID.String())
		s.mu.Unlock()

		return nil
	case "auth":
		var authPayload domain.AuthMessage

		if err := json.Unmarshal(msg.Payload, &authPayload); err != nil {
			return err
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
	driverUUID, _ := uuid.FromString(driverID)

	rideUUID, err := uuid.FromString(rideID)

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

	err = qtx.UpdateRideMatched(ctx, sqlc.UpdateRideMatchedParams{DriverID: &driverUUID, ID: rideUUID})

	if err != nil {
		return err
	}

	if err = UpdateDriverStatus(ctx, qtx, driverUUID, core.DriverStatusEnRoute); err != nil {
		return err
	}
	resp := events.DriverMatchedEvent{
		RideID:    rideUUID,
		DriverID:  driverUUID,
		Status:    core.DriverStatusEnRoute,
		Timestamp: time.Now().UTC(),
	}

	location, err := getCurrLocation(ctx, qtx, driverUUID)
	if err != nil {
		return err
	}
	resp.DriverLocation = location

	if err = s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.response.%s", rideID),
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        resp.Payload(),
		},
	}); err != nil {
		return err
	}

	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: "driver.status.accepted",
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        resp.Payload(),
		},
	})
}

func (s *MatchingService) Reject(ctx context.Context, driverID, rideID string) error {
	driverUUID, err := uuid.FromString(driverID)
	if err != nil {
		return err
	}
	rideUUID, err := uuid.FromString(rideID)
	if err != nil {
		return err
	}

	resp := events.DriverCancelledEvent{
		RideID:    rideUUID,
		DriverID:  driverUUID,
		Timestamp: time.Now().UTC(),
	}

	body, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: "driver.response.reject",
		Message: amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	})
}
