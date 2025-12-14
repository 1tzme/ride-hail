package rideservice

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ride-hail/internal/config"
	sqlc "ride-hail/internal/pkg/db"
	"ride-hail/internal/pkg/server"
	"ride-hail/internal/ride/app/router"
	"ride-hail/pkg/logger"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/postgres"
	"ride-hail/pkg/shutdown"
)

func main() {
	// Initialize logger
	if _, err := logger.InitLogger("INFO", false); err != nil {
		slog.Error("Failed to initialize logger", "error", err)
		os.Exit(1)
	}
	slog.Info("Starting Ride-Hail System")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	if err := cfg.Validate(); err != nil {
		slog.Error("Invalid configuration", "error", err)
		os.Exit(1)
	}

	// Initialize database connection
	pgConfig := postgres.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.Database,
	}

	pgClient, err := postgres.NewClient(pgConfig)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	queries := sqlc.New(pgClient.Pool)
	slog.Info("Database initialized")

	// Initialize RabbitMQ connection
	mqConfig, err := mq.LoadMqConfig()
	if err != nil {
		slog.Error("Failed to load MQ config", "error", err)
		os.Exit(1)
	}

	mqConn, err := mq.Connect(mqConfig)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ", "error", err)
		os.Exit(1)
	}

	mqClient, err := mq.NewClient(mqConn)
	if err != nil {
		slog.Error("Failed to create MQ client", "error", err)
		os.Exit(1)
	}
	slog.Info("RabbitMQ initialized")

	// Initialize WebSocket manager
	wsManager := server.NewManager()
	slog.Info("WebSocket manager initialized")

	// Setup HTTP server for Ride Service
	rideRouter := router.NewRouter(queries, mqClient, wsManager)
	rideServer := server.NewServer(cfg.Services.RideService)
	rideServer.RegisterHandler(rideRouter)

	// Setup graceful shutdown
	gracefulShutdown := shutdown.New(30 * time.Second)

	// Register shutdown handlers
	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Shutting down HTTP server")
		return rideServer.Shutdown(ctx)
	})

	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Closing WebSocket connections")
		return wsManager.Shutdown()
	})

	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Closing RabbitMQ connection")
		return mqClient.Close()
	})

	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Closing database connection")
		pgClient.Close()
		return nil
	})

	// Start HTTP server in a goroutine
	go func() {
		slog.Info("Starting Ride Service", "port", cfg.Services.RideService)
		if err := rideServer.Start(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	gracefulShutdown.Wait()
}
