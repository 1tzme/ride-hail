package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigFromEnv_Defaults(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("RABBITMQ_HOST", "")
	t.Setenv("RABBITMQ_PORT", "")
	t.Setenv("RABBITMQ_USER", "")
	t.Setenv("RABBITMQ_PASSWORD", "")
	t.Setenv("WS_PORT", "")
	t.Setenv("RIDE_SERVICE_PORT", "")
	t.Setenv("DRIVER_LOCATION_SERVICE_PORT", "")
	t.Setenv("ADMIN_SERVICE_PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("ENVIRONMENT", "")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("LoadConfigFromEnv() error = %v", err)
	}

	if cfg.Database.Host != "localhost" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "localhost")
	}
	if cfg.Database.Port != "5432" {
		t.Fatalf("Database.Port = %q, want %q", cfg.Database.Port, "5432")
	}
	if cfg.Database.User != "ridehail_user" {
		t.Fatalf("Database.User = %q, want %q", cfg.Database.User, "ridehail_user")
	}
	if cfg.Database.Password != "ridehail_pass" {
		t.Fatalf("Database.Password = %q, want %q", cfg.Database.Password, "ridehail_pass")
	}
	if cfg.Database.Database != "ridehail_db" {
		t.Fatalf("Database.Database = %q, want %q", cfg.Database.Database, "ridehail_db")
	}

	if cfg.RabbitMQ.Host != "localhost" {
		t.Fatalf("RabbitMQ.Host = %q, want %q", cfg.RabbitMQ.Host, "localhost")
	}
	if cfg.RabbitMQ.Port != "5672" {
		t.Fatalf("RabbitMQ.Port = %q, want %q", cfg.RabbitMQ.Port, "5672")
	}
	if cfg.RabbitMQ.User != "guest" {
		t.Fatalf("RabbitMQ.User = %q, want %q", cfg.RabbitMQ.User, "guest")
	}
	if cfg.RabbitMQ.Password != "guest" {
		t.Fatalf("RabbitMQ.Password = %q, want %q", cfg.RabbitMQ.Password, "guest")
	}

	if cfg.WebSocket.Port != 8080 {
		t.Fatalf("WebSocket.Port = %d, want %d", cfg.WebSocket.Port, 8080)
	}
	if cfg.Services.RideService != 3000 {
		t.Fatalf("Services.RideService = %d, want %d", cfg.Services.RideService, 3000)
	}
	if cfg.Services.DriverLocationService != 3001 {
		t.Fatalf("Services.DriverLocationService = %d, want %d", cfg.Services.DriverLocationService, 3001)
	}
	if cfg.Services.AdminService != 3004 {
		t.Fatalf("Services.AdminService = %d, want %d", cfg.Services.AdminService, 3004)
	}
	if cfg.LogLevel != "INFO" {
		t.Fatalf("LogLevel = %q, want %q", cfg.LogLevel, "INFO")
	}
	if cfg.Env != "development" {
		t.Fatalf("Env = %q, want %q", cfg.Env, "development")
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestLoadConfigFromEnv_InvalidPorts(t *testing.T) {
	testCases := []struct {
		name    string
		envKey  string
		envVal  string
		wantMsg string
	}{
		{name: "WS_PORT", envKey: "WS_PORT", envVal: "nope", wantMsg: "invalid WS_PORT"},
		{name: "RIDE_SERVICE_PORT", envKey: "RIDE_SERVICE_PORT", envVal: "nope", wantMsg: "invalid RIDE_SERVICE_PORT"},
		{name: "DRIVER_LOCATION_SERVICE_PORT", envKey: "DRIVER_LOCATION_SERVICE_PORT", envVal: "nope", wantMsg: "invalid DRIVER_LOCATION_SERVICE_PORT"},
		{name: "ADMIN_SERVICE_PORT", envKey: "ADMIN_SERVICE_PORT", envVal: "nope", wantMsg: "invalid ADMIN_SERVICE_PORT"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Ensure other port env vars are valid so we isolate the failure.
			t.Setenv("WS_PORT", "8080")
			t.Setenv("RIDE_SERVICE_PORT", "3000")
			t.Setenv("DRIVER_LOCATION_SERVICE_PORT", "3001")
			t.Setenv("ADMIN_SERVICE_PORT", "3004")
			t.Setenv(tc.envKey, tc.envVal)

			_, err := LoadConfigFromEnv()
			if err == nil {
				t.Fatalf("LoadConfigFromEnv() expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Fatalf("error = %q, want to contain %q", err.Error(), tc.wantMsg)
			}
		})
	}
}

func TestLoadConfigFromYAML_ValuesAndDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := strings.TrimSpace(`
database:
  host: db.internal
  port: 5433
  user: test_user
  password: test_pass
  database: test_db

rabbitmq:
  host: mq.internal

websocket:
  port: 9090

services:
  ride_service: 4000
  driver_location_service: 4001
  admin_service: 4004

log_level: DEBUG
environment: production
`) + "\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := LoadConfigFromYAML(path)
	if err != nil {
		t.Fatalf("LoadConfigFromYAML() error = %v", err)
	}

	if cfg.Database.Host != "db.internal" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "db.internal")
	}
	if cfg.Database.Port != "5433" {
		t.Fatalf("Database.Port = %q, want %q", cfg.Database.Port, "5433")
	}
	if cfg.Database.User != "test_user" {
		t.Fatalf("Database.User = %q, want %q", cfg.Database.User, "test_user")
	}
	if cfg.Database.Password != "test_pass" {
		t.Fatalf("Database.Password = %q, want %q", cfg.Database.Password, "test_pass")
	}
	if cfg.Database.Database != "test_db" {
		t.Fatalf("Database.Database = %q, want %q", cfg.Database.Database, "test_db")
	}

	// Defaults when keys are omitted
	if cfg.RabbitMQ.Port != "5672" {
		t.Fatalf("RabbitMQ.Port = %q, want default %q", cfg.RabbitMQ.Port, "5672")
	}
	if cfg.RabbitMQ.User != "guest" {
		t.Fatalf("RabbitMQ.User = %q, want default %q", cfg.RabbitMQ.User, "guest")
	}
	if cfg.RabbitMQ.Password != "guest" {
		t.Fatalf("RabbitMQ.Password = %q, want default %q", cfg.RabbitMQ.Password, "guest")
	}

	if cfg.WebSocket.Port != 9090 {
		t.Fatalf("WebSocket.Port = %d, want %d", cfg.WebSocket.Port, 9090)
	}
	if cfg.Services.RideService != 4000 {
		t.Fatalf("Services.RideService = %d, want %d", cfg.Services.RideService, 4000)
	}
	if cfg.Services.DriverLocationService != 4001 {
		t.Fatalf("Services.DriverLocationService = %d, want %d", cfg.Services.DriverLocationService, 4001)
	}
	if cfg.Services.AdminService != 4004 {
		t.Fatalf("Services.AdminService = %d, want %d", cfg.Services.AdminService, 4004)
	}
	if cfg.LogLevel != "DEBUG" {
		t.Fatalf("LogLevel = %q, want %q", cfg.LogLevel, "DEBUG")
	}
	if cfg.Env != "production" {
		t.Fatalf("Env = %q, want %q", cfg.Env, "production")
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestLoadConfig_PrefersYAMLWhenPresent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := strings.TrimSpace(`
database:
  host: yaml-db
  database: yaml-name
services:
  ride_service: 3333
`) + "\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWD) })

	// Set env vars that would differ if env was used.
	t.Setenv("DB_HOST", "env-db")
	t.Setenv("DB_NAME", "env-name")
	t.Setenv("RIDE_SERVICE_PORT", "9999")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.Database.Host != "yaml-db" {
		t.Fatalf("Database.Host = %q, want %q", cfg.Database.Host, "yaml-db")
	}
	if cfg.Database.Database != "yaml-name" {
		t.Fatalf("Database.Database = %q, want %q", cfg.Database.Database, "yaml-name")
	}
	if cfg.Services.RideService != 3333 {
		t.Fatalf("Services.RideService = %d, want %d", cfg.Services.RideService, 3333)
	}
}

func TestHelpers_MapExtractors(t *testing.T) {
	m := map[string]interface{}{
		"s": "hello",
		"i": 123,
		"is": "456",
		"bad": "nope",
		"ns": 789,
	}

	if got := getStringFromMap(m, "s", "def"); got != "hello" {
		t.Fatalf("getStringFromMap(s) = %q, want %q", got, "hello")
	}
	if got := getStringFromMap(m, "missing", "def"); got != "def" {
		t.Fatalf("getStringFromMap(missing) = %q, want %q", got, "def")
	}
	if got := getStringFromMap(m, "ns", "def"); got != "def" {
		t.Fatalf("getStringFromMap(non-string) = %q, want %q", got, "def")
	}

	if got := getIntFromMap(m, "i", 1); got != 123 {
		t.Fatalf("getIntFromMap(i) = %d, want %d", got, 123)
	}
	if got := getIntFromMap(m, "is", 1); got != 456 {
		t.Fatalf("getIntFromMap(is) = %d, want %d", got, 456)
	}
	if got := getIntFromMap(m, "bad", 7); got != 7 {
		t.Fatalf("getIntFromMap(bad) = %d, want %d", got, 7)
	}
	if got := getIntFromMap(m, "missing", 9); got != 9 {
		t.Fatalf("getIntFromMap(missing) = %d, want %d", got, 9)
	}
}

func TestValidate_Errors(t *testing.T) {
	base := func() *ServiceConfig {
		return &ServiceConfig{
			Database: DatabaseConfig{Host: "h", Port: "5432", User: "u", Password: "p", Database: "db"},
			RabbitMQ: RabbitMQConfig{Host: "h", Port: "5672", User: "u", Password: "p"},
			WebSocket: WebSocketConfig{Port: 8080},
			Services: ServicesConfig{RideService: 3000, DriverLocationService: 3001, AdminService: 3004},
			LogLevel: "INFO",
			Env:      "development",
		}
	}

	{
		cfg := base()
		cfg.Database.Host = ""
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "database host") {
			t.Fatalf("Validate() error = %v, want database host error", err)
		}
	}

	{
		cfg := base()
		cfg.Database.Database = ""
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "database name") {
			t.Fatalf("Validate() error = %v, want database name error", err)
		}
	}

	{
		cfg := base()
		cfg.RabbitMQ.Host = ""
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "rabbitmq host") {
			t.Fatalf("Validate() error = %v, want rabbitmq host error", err)
		}
	}

	{
		cfg := base()
		cfg.WebSocket.Port = 0
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "websocket port") {
			t.Fatalf("Validate() error = %v, want websocket port error", err)
		}
	}
}

func TestConnStrings(t *testing.T) {
	cfg := &ServiceConfig{
		Database: DatabaseConfig{
			Host:     "db",
			Port:     "5432",
			User:     "user",
			Password: "pass",
			Database: "name",
		},
		RabbitMQ: RabbitMQConfig{
			Host:     "mq",
			Port:     "5672",
			User:     "u",
			Password: "p",
		},
	}

	if got, want := cfg.DatabaseConnString(), "postgres://user:pass@db:5432/name"; got != want {
		t.Fatalf("DatabaseConnString() = %q, want %q", got, want)
	}
	if got, want := cfg.RabbitMQURL(), "amqp://u:p@mq:5672/"; got != want {
		t.Fatalf("RabbitMQURL() = %q, want %q", got, want)
	}
}
