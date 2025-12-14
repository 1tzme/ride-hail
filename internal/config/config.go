package config

import (
	"fmt"
	"os"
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

// LoadConfig loads configuration from environment variables or config.yaml
func LoadConfig() (*ServiceConfig, error) {
	// Try to load from config.yaml first
	if _, err := os.Stat("config.yaml"); err == nil {
		return LoadConfigFromYAML("config.yaml")
	}

	// Fall back to environment variables
	return LoadConfigFromEnv()
}

// LoadConfigFromYAML loads configuration from a YAML file
func LoadConfigFromYAML(path string) (*ServiceConfig, error) {
	data, err := utils.ParseYAML(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	cfg := &ServiceConfig{}

	// Parse database config
	if db, ok := data["database"].(map[string]interface{}); ok {
		cfg.Database.Host = getStringFromMap(db, "host", "localhost")
		cfg.Database.Port = getStringFromMap(db, "port", "5432")
		cfg.Database.User = getStringFromMap(db, "user", "ridehail_user")
		cfg.Database.Password = getStringFromMap(db, "password", "ridehail_pass")
		cfg.Database.Database = getStringFromMap(db, "database", "ridehail_db")
	}

	// Parse RabbitMQ config
	if mq, ok := data["rabbitmq"].(map[string]interface{}); ok {
		cfg.RabbitMQ.Host = getStringFromMap(mq, "host", "localhost")
		cfg.RabbitMQ.Port = getStringFromMap(mq, "port", "5672")
		cfg.RabbitMQ.User = getStringFromMap(mq, "user", "guest")
		cfg.RabbitMQ.Password = getStringFromMap(mq, "password", "guest")
	}

	// Parse WebSocket config
	if ws, ok := data["websocket"].(map[string]interface{}); ok {
		cfg.WebSocket.Port = getIntFromMap(ws, "port", 8080)
	}

	// Parse services config
	if services, ok := data["services"].(map[string]interface{}); ok {
		cfg.Services.RideService = getIntFromMap(services, "ride_service", 3000)
		cfg.Services.DriverLocationService = getIntFromMap(services, "driver_location_service", 3001)
		cfg.Services.AdminService = getIntFromMap(services, "admin_service", 3004)
	}

	// Parse application config
	cfg.LogLevel = getStringFromMap(data, "log_level", "INFO")
	cfg.Env = getStringFromMap(data, "environment", "development")

	return cfg, nil
}

// LoadConfigFromEnv loads configuration from environment variables
func LoadConfigFromEnv() (*ServiceConfig, error) {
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

// Helper functions to safely extract values from maps
func getStringFromMap(m map[string]interface{}, key string, defaultVal string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultVal
}

func getIntFromMap(m map[string]interface{}, key string, defaultVal int) int {
	if val, ok := m[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case string:
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
	}
	return defaultVal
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
