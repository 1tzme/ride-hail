package adminservice

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ride-hail/internal/config"
	sqlc "ride-hail/internal/pkg/db"
	"ride-hail/internal/pkg/server"
	"ride-hail/pkg/logger"
	"ride-hail/pkg/postgres"
	"ride-hail/pkg/shutdown"
)

func main() {
	// Initialize logger
	if _, err := logger.InitLogger("INFO", false); err != nil {
		slog.Error("Failed to initialize logger", "error", err)
		os.Exit(1)
	}
	slog.Info("Starting Admin Service")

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

	// Setup HTTP server for Admin Service
	// TODO: Create admin router when implementing Phase 5
	adminHandler := http.NewServeMux()
	adminHandler.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	adminServer := server.NewServer(cfg.Services.AdminService)
	adminServer.RegisterHandler(adminHandler)

	// Setup graceful shutdown
	gracefulShutdown := shutdown.New(30 * time.Second)

	// Register shutdown handlers
	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Shutting down HTTP server")
		return adminServer.Shutdown(ctx)
	})

	gracefulShutdown.Register(func(ctx context.Context) error {
		slog.Info("Closing database connection")
		pgClient.Close()
		return nil
	})

	// Start HTTP server in a goroutine
	go func() {
		slog.Info("Starting Admin Service", "port", cfg.Services.AdminService)
		if err := adminServer.Start(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	gracefulShutdown.Wait()
}
