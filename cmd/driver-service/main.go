package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ride-hail/internal/config"
	sqlc "ride-hail/internal/pkg/db"
	"ride-hail/internal/pkg/server"
	"ride-hail/internal/services"
	"ride-hail/pkg/logger"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/postgres"
	"ride-hail/pkg/runner"
	"ride-hail/pkg/shutdown"
)

func main() {
	// Initialize logger
	if _, err := logger.InitLogger("INFO", false); err != nil {
		slog.Error("Failed to initialize logger", "error", err)
		os.Exit(1)
	}
	slog.Info("Starting Driver Location Service")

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

	_ = sqlc.New(pgClient.Pool)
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

	// Setup HTTP server for Driver Service
	// TODO: Create driver router when implementing Phase 4
	driverHandler := http.NewServeMux()
	driverHandler.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	driverServer := server.NewServer(cfg.Services.DriverLocationService)
	driverServer.RegisterHandler(driverHandler)

	// Create service runner and register services
	serviceRunner := runner.New()
	serviceRunner.Register(services.NewDatabaseService("Database", pgClient))
	serviceRunner.Register(services.NewRabbitMQService("RabbitMQ", mqClient))
	serviceRunner.Register(services.NewWebSocketService("WebSocket", wsManager))
	serviceRunner.Register(services.NewHTTPService("DriverHTTP", driverServer))

	// Setup graceful shutdown
	gracefulShutdown := shutdown.New(30 * time.Second)
	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Stopping all services")
		return serviceRunner.StopAll(ctx)
	})

	// Start all services
	if err := serviceRunner.StartAll(context.Background()); err != nil {
		slog.Error("Failed to start services", "error", err)
		os.Exit(1)
	}

	// Monitor service errors in background
	go func() {
		if err := <-serviceRunner.ErrorChannel(); err != nil {
			slog.Error("Service error detected", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	gracefulShutdown.Wait()
}
