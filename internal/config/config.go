package config

import (
	"fmt"
	"ride-hail/pkg/utils"
	"strconv"
)

// ServiceConfig holds all service configurations
type ServiceConfig struct {
	Database  DatabaseConfig
	RabbitMQ  RabbitMQConfig
	WebSocket WebSocketConfig
	Services  ServicesConfig
	LogLevel  string
	Env       string
}

// DatabaseConfig holds database connection parameters
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

// RabbitMQConfig holds RabbitMQ connection parameters
type RabbitMQConfig struct {
	Host     string
	Port     string
	User     string
	Password string
}

// WebSocketConfig holds WebSocket server configuration
type WebSocketConfig struct {
	Port int
}

// ServicesConfig holds service port configurations
type ServicesConfig struct {
	RideService           int
	DriverLocationService int
	AdminService          int
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*ServiceConfig, error) {
	// Parse integer ports
	wsPort, err := strconv.Atoi(utils.GetEnv("WS_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid WS_PORT: %w", err)
	}

	ridePort, err := strconv.Atoi(utils.GetEnv("RIDE_SERVICE_PORT", "3000"))
	if err != nil {
		return nil, fmt.Errorf("invalid RIDE_SERVICE_PORT: %w", err)
	}

	driverPort, err := strconv.Atoi(utils.GetEnv("DRIVER_LOCATION_SERVICE_PORT", "3001"))
	if err != nil {
		return nil, fmt.Errorf("invalid DRIVER_LOCATION_SERVICE_PORT: %w", err)
	}

	adminPort, err := strconv.Atoi(utils.GetEnv("ADMIN_SERVICE_PORT", "3004"))
	if err != nil {
		return nil, fmt.Errorf("invalid ADMIN_SERVICE_PORT: %w", err)
	}

	return &ServiceConfig{
		Database: DatabaseConfig{
			Host:     utils.GetEnv("DB_HOST", "localhost"),
			Port:     utils.GetEnv("DB_PORT", "5432"),
			User:     utils.GetEnv("DB_USER", "ridehail_user"),
			Password: utils.GetEnv("DB_PASSWORD", "ridehail_pass"),
			Database: utils.GetEnv("DB_NAME", "ridehail_db"),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     utils.GetEnv("RABBITMQ_HOST", "localhost"),
			Port:     utils.GetEnv("RABBITMQ_PORT", "5672"),
			User:     utils.GetEnv("RABBITMQ_USER", "guest"),
			Password: utils.GetEnv("RABBITMQ_PASSWORD", "guest"),
		},
		WebSocket: WebSocketConfig{
			Port: wsPort,
		},
		Services: ServicesConfig{
			RideService:           ridePort,
			DriverLocationService: driverPort,
			AdminService:          adminPort,
		},
		LogLevel: utils.GetEnv("LOG_LEVEL", "INFO"),
		Env:      utils.GetEnv("ENVIRONMENT", "development"),
	}, nil
}

// Validate checks if the configuration is valid
func (c *ServiceConfig) Validate() error {
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}
	if c.RabbitMQ.Host == "" {
		return fmt.Errorf("rabbitmq host is required")
	}
	if c.WebSocket.Port < 1 || c.WebSocket.Port > 65535 {
		return fmt.Errorf("websocket port must be between 1 and 65535")
	}
	if c.Services.RideService < 1 || c.Services.RideService > 65535 {
		return fmt.Errorf("ride service port must be between 1 and 65535")
	}
	if c.Services.DriverLocationService < 1 || c.Services.DriverLocationService > 65535 {
		return fmt.Errorf("driver location service port must be between 1 and 65535")
	}
	if c.Services.AdminService < 1 || c.Services.AdminService > 65535 {
		return fmt.Errorf("admin service port must be between 1 and 65535")
	}
	return nil
}

// DatabaseConnString returns the PostgreSQL connection string
func (c *ServiceConfig) DatabaseConnString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.Database,
	)
}

// RabbitMQURL returns the RabbitMQ connection URL
func (c *ServiceConfig) RabbitMQURL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/",
		c.RabbitMQ.User,
		c.RabbitMQ.Password,
		c.RabbitMQ.Host,
		c.RabbitMQ.Port,
	)
}
