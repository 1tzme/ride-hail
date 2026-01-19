package deps

import (
	"context"
	"fmt"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/services/admin"
	"ride-hail/internal/services/driver"
	driver_api "ride-hail/internal/services/driver/api"
	"ride-hail/internal/services/ride"
	ride_api "ride-hail/internal/services/ride/api"
	"ride-hail/internal/shared/config"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Container holds all application dependencies
type Container struct {
	// Infrastructure
	Pool               *pgxpool.Pool
	Publisher          *mq.Publisher
	ListenerConnection *amqp.Connection

	// Services
	AuthService   *auth.AuthService
	RideService   *ride.RideService
	DriverService *driver.DriverService
	AdminService  *admin.AdminService

	// APIs
	RideApi   *ride_api.RideAPI
	DriverApi *driver_api.DriverApi
	AdminApi  *admin.AdminApi
}

// NewContainer creates and initializes all dependencies
func NewContainer(ctx context.Context, cfg config.Config) (*Container, error) {
	c := &Container{}

	// Initialize infrastructure
	if err := c.initPostgres(ctx, cfg); err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	if err := c.initPublisher(ctx, cfg); err != nil {
		return nil, fmt.Errorf("init publisher: %w", err)
	}

	if err := c.initListenerConnection(ctx, cfg); err != nil {
		return nil, fmt.Errorf("init listener: %w", err)
	}

	// Initialize services
	c.initServices()

	// Initialize APIs
	c.initAPIs(cfg)

	return c, nil
}

func (c *Container) initPostgres(ctx context.Context, cfg config.Config) error {
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseConnString())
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

	c.Pool = pool
	return nil
}

func (c *Container) initPublisher(ctx context.Context, cfg config.Config) error {
	conn, err := amqp.DialConfig(
		cfg.RabbitMQURL(),
		amqp.Config{
			Heartbeat: 10 * time.Second,
			Locale:    "en_US",
			Dial:      amqp.DefaultDial(5 * time.Second),
		},
	)
	if err != nil {
		return fmt.Errorf("rabbit connect: %w", err)
	}

	publisher, err := mq.NewPublisherPool(conn, 10)
	if err != nil {
		return fmt.Errorf("create publisher pool: %w", err)
	}

	c.Publisher = publisher
	return nil
}

func (c *Container) initListenerConnection(ctx context.Context, cfg config.Config) error {
	conn, err := amqp.DialConfig(
		cfg.RabbitMQURL(),
		amqp.Config{
			Heartbeat: 10 * time.Second,
			Locale:    "en_US",
			Dial:      amqp.DefaultDial(5 * time.Second),
		},
	)
	if err != nil {
		return fmt.Errorf("rabbit connect: %w", err)
	}

	c.ListenerConnection = conn
	return nil
}

func (c *Container) initServices() {
	queries := sqlc.New(c.Pool)

	c.AuthService = auth.NewAuthService(*queries)
	c.RideService = ride.NewRideService(c.Pool, queries, c.Publisher, c.ListenerConnection)
	c.DriverService = driver.NewDriverService(c.Pool, queries, c.Publisher)
	c.AdminService = admin.NewAdminService(queries)
}

func (c *Container) initAPIs(cfg config.Config) {
	c.RideApi = ride_api.NewRideAPI(c.AuthService, c.RideService, cfg.Ports.Ride())
	c.DriverApi = driver_api.NewDriverApi(c.AuthService, c.DriverService, cfg.Ports.DriverLocation())
	c.AdminApi = admin.NewAdminApi(c.AuthService, c.AdminService, cfg.Ports.Admin())
}

// Close closes all infrastructure connections
func (c *Container) Close() error {
	if c.Pool != nil {
		c.Pool.Close()
	}

	if c.Publisher != nil {
		if err := c.Publisher.Close(); err != nil {
			return err
		}
	}

	if c.ListenerConnection != nil {
		if err := c.ListenerConnection.Close(); err != nil {
			return err
		}
	}

	return nil
}
