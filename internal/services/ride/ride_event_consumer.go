package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/events"
	"ride-hail/pkg/group"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/ws"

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

	g.Go(func() error {
		return s.listenDriverResponses(gCtx)
	})

	g.Go(func() error {
		return s.listenLocationUpdates(gCtx)
	})
	g.Go(func() error {
		s.listenWs(gCtx)
		return nil
	})
	if err := g.Wait(); err !=context.Canceled && err !=nil{
		return err
	}
	return nil
}

func (s *RideEventConsumer) listenDriverResponses(ctx context.Context) error {
	return mq.Listen(
		ctx,
		s.consumer,
		"driver_responses",
		15,
		20,
		s.handleDriverResponse,
	)
}

func (s *RideEventConsumer) listenLocationUpdates(ctx context.Context) error {
	return mq.Listen(
		ctx,
		s.consumer,
		"location_updates",
		15,
		20,
		s.handleLocationUpdate,
	)
}

func (s *RideEventConsumer) handleDriverResponse(ctx context.Context, msg amqp091.Delivery) error {
	var rideId events.RideId
	if err := json.Unmarshal(msg.Body, &rideId); err != nil {
		return err
	}
	ride, err := s.queries.GetRideByID(ctx, rideId.RideID)
	if err != nil {
		return err
	}
	s.wsWriteCh <- ws.WriteToWs{
		Payload:    msg.Body,
		ConsumerID: ride.PassengerID,
	}
	return nil
}

func (s *RideEventConsumer) handleLocationUpdate(ctx context.Context, msg amqp091.Delivery) error {
	var locationUpdateEvent events.DriverLocationUpdatedEvent
	if err := json.Unmarshal(msg.Body, &locationUpdateEvent) ; err != nil {
		return err
	}
	ride, err := s.queries.GetRideByID(ctx, locationUpdateEvent.RideID)
	if err != nil {
		return err
	}
	s.wsWriteCh <- ws.WriteToWs{
		Payload:    msg.Body,
		ConsumerID: ride.PassengerID,
	}
	return nil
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
