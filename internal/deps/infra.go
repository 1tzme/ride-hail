package deps

import (
	"context"
	"fmt"
	"time"

	"ride-hail/internal/shared/config"
	"ride-hail/pkg/mq"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

type InfraDeps struct {
	Pool               *pgxpool.Pool
	Publisher          *mq.Publisher
	ListenerConnection *amqp.Connection
}

type infraOption func(*InfraDeps) error

func NewInfraDeps(opts ...infraOption) (*InfraDeps, error) {
	deps := &InfraDeps{}

	for _, opt := range opts {
		if err := opt(deps); err != nil {
			return nil, err
		}
	}

	return deps, nil
}

func WithPostgres(ctx context.Context, config config.Config) infraOption {
	return func(deps *InfraDeps) error {
		poolConfig, err := pgxpool.ParseConfig(
			config.DatabaseConnString(),
		)
		if err != nil {
			return err
		}

		poolConfig.MaxConns = 20
		poolConfig.MinConns = 5

		poolConfig.MaxConnLifetime = time.Hour
		poolConfig.MaxConnIdleTime = 30 * time.Minute

		poolConfig.HealthCheckPeriod = time.Minute
		poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second

		pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
		if err != nil {
			return err
		}
		if err := pool.Ping(ctx); err != nil {
			return err
		}

		deps.Pool = pool

		return nil
	}
}

func WithPublisherConnection(ctx context.Context, config config.Config) infraOption {
	return func(deps *InfraDeps) error {
		conn, err := amqp.DialConfig(

			config.RabbitMQURL(),

			amqp.Config{
				Heartbeat: 10 * time.Second,
				Locale:    "en_US",
				Dial:      amqp.DefaultDial(5 * time.Second),
			},
		)
		if err != nil {
			return fmt.Errorf("rabbit connect: %w", err)
		}
		deps.Publisher, err = mq.NewPublisherPool(conn, 10)
		if err != nil {
			return fmt.Errorf("create publisher pool: %w", err)
		}
		return nil
	}
}

func WithListenerConnection(ctx context.Context, config config.Config) infraOption {
	return func(deps *InfraDeps) error {
		conn, err := amqp.DialConfig(

			config.RabbitMQURL(),

			amqp.Config{
				Heartbeat: 10 * time.Second,
				Locale:    "en_US",
				Dial:      amqp.DefaultDial(5 * time.Second),
			},
		)
		if err != nil {
			return fmt.Errorf("rabbit connect: %w", err)
		}
		deps.ListenerConnection = conn
		return nil
	}
}

func (deps *InfraDeps) CloseInfraDeps() error {
	if deps.Pool != nil {
		deps.Pool.Close()
	}

	if deps.Publisher != nil {
		if err := deps.Publisher.Close(); err != nil {
			return err
		}
	}

	if deps.ListenerConnection != nil {
		if err := deps.ListenerConnection.Close(); err != nil {
			return err
		}
	}

	return nil
}
