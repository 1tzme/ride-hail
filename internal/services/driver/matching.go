package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"ride-hail/internal/auth"
	"ride-hail/pkg/group"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/ws"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
)

// MatchingService handles real-time driver-ride matching via RabbitMQ and WebSocket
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

// NewMatchingService creates a new matching service instance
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

// WithWsReqCh configures the WebSocket read channel
func (s *MatchingService) WithWsReqCh(ch <-chan ws.ReadFromWs) {
	s.wsReadCh = ch
}

// WriteChannel returns the WebSocket write channel
func (s *MatchingService) WriteChannel() chan ws.WriteToWs {
	return s.wsWriteCh
}

// Start begins listening to RabbitMQ and WebSocket channels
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

// listenRabbitMQ consumes ride request messages from RabbitMQ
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

// listenWs processes driver responses from WebSocket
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

// handleWsRequest processes WebSocket messages from drivers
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
			Payload:    []byte(`{"type":"auth_success"}`),
			ConsumerID: msg.ProducerID,
		}:
		}

	default:
		return fmt.Errorf("unsupported ws message type: %s", envelope.Type)
	}
	return nil
}
