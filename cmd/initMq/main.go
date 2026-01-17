package initmq

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"ride-hail/internal/shared/config"
	"ride-hail/pkg/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if _, err := logger.InitLogger("INFO", false); err != nil {
		slog.Error("Failed to initialize logger", "error", err)
		os.Exit(1)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Failed to load config:", err)
		os.Exit(1)
	}

	conn, err := amqp.DialConfig(cfg.RabbitMQURL(), amqp.Config{
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
		Dial:      amqp.DefaultDial(5 * time.Second),
	})
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		slog.Error("Failed to create RabbitMQ channel", "error", err)
		os.Exit(1)
	}
	defer ch.Close()

	if err := initializeTopology(ch); err != nil {
		slog.Error("Failed to initialize topology", "error", err)
		os.Exit(1)
	}

	slog.Info("RabbitMQ topology initialized successfully")
}

func initializeTopology(ch *amqp.Channel) error {
	slog.Info("Creating exchanges...")

	if err := ch.ExchangeDeclare("ride_topic", "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to create ride_topic exchange: %w", err)
	}
	slog.Info("Created exchange", "name", "ride_topic", "type", "topic")

	if err := ch.ExchangeDeclare("driver_topic", "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to create driver_topic exchange: %w", err)
	}
	slog.Info("Created exchange", "name", "driver_topic", "type", "topic")

	if err := ch.ExchangeDeclare("location_fanout", "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to create location_fanout exchange: %w", err)
	}
	slog.Info("Created exchange", "name", "location_fanout", "type", "fanout")

	if err := ch.ExchangeDeclare("dlx", "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to create dlx exchange: %w", err)
	}
	slog.Info("Created exchange", "name", "dlx", "type", "topic")

	slog.Info("Creating queues...")

	dlxArgs := amqp.Table{
		"x-dead-letter-exchange": "dlx",
	}

	if _, err := ch.QueueDeclare("ride_requests", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create ride_requests queue: %w", err)
	}
	slog.Info("Created queue", "name", "ride_requests")

	if _, err := ch.QueueDeclare("ride_status", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create ride_status queue: %w", err)
	}
	slog.Info("Created queue", "name", "ride_status")

	if _, err := ch.QueueDeclare("driver_matching", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create driver_matching queue: %w", err)
	}
	slog.Info("Created queue", "name", "driver_matching")

	if _, err := ch.QueueDeclare("driver_responses", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create driver_responses queue: %w", err)
	}
	slog.Info("Created queue", "name", "driver_responses")

	if _, err := ch.QueueDeclare("driver_status", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create driver_status queue: %w", err)
	}
	slog.Info("Created queue", "name", "driver_status")

	if _, err := ch.QueueDeclare("location_updates_ride", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create location_updates_ride queue: %w", err)
	}
	slog.Info("Created queue", "name", "location_updates_ride")

	if _, err := ch.QueueDeclare("location_updates_admin", true, false, false, false, dlxArgs); err != nil {
		return fmt.Errorf("failed to create location_updates_admin queue: %w", err)
	}
	slog.Info("Created queue", "name", "location_updates_admin")

	if _, err := ch.QueueDeclare("dead_letters", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to create dead_letters queue: %w", err)
	}
	slog.Info("Created queue", "name", "dead_letters")

	slog.Info("Creating queue bindings...")

	if err := ch.QueueBind("ride_requests", "ride.request.*", "ride_topic", false, nil); err != nil {
		return fmt.Errorf("failed to bind ride_requests: %w", err)
	}
	slog.Info("Created binding", "queue", "ride_requests", "exchange", "ride_topic", "key", "ride.request.*")

	if err := ch.QueueBind("ride_status", "ride.status.*", "ride_topic", false, nil); err != nil {
		return fmt.Errorf("failed to bind ride_status: %w", err)
	}
	slog.Info("Created binding", "queue", "ride_status", "exchange", "ride_topic", "key", "ride.status.*")

	if err := ch.QueueBind("driver_matching", "ride.request.*", "ride_topic", false, nil); err != nil {
		return fmt.Errorf("failed to bind driver_matching: %w", err)
	}
	slog.Info("Created binding", "queue", "driver_matching", "exchange", "ride_topic", "key", "ride.request.*")

	if err := ch.QueueBind("driver_responses", "driver.response.*", "driver_topic", false, nil); err != nil {
		return fmt.Errorf("failed to bind driver_responses: %w", err)
	}
	slog.Info("Created binding", "queue", "driver_responses", "exchange", "driver_topic", "key", "driver.response.*")

	if err := ch.QueueBind("driver_status", "driver.status.*", "driver_topic", false, nil); err != nil {
		return fmt.Errorf("failed to bind driver_status: %w", err)
	}
	slog.Info("Created binding", "queue", "driver_status", "exchange", "driver_topic", "key", "driver.status.*")

	if err := ch.QueueBind("location_updates_ride", "", "location_fanout", false, nil); err != nil {
		return fmt.Errorf("failed to bind location_updates_ride: %w", err)
	}
	slog.Info("Created binding", "queue", "location_updates_ride", "exchange", "location_fanout")

	if err := ch.QueueBind("location_updates_admin", "", "location_fanout", false, nil); err != nil {
		return fmt.Errorf("failed to bind location_updates_admin: %w", err)
	}
	slog.Info("Created binding", "queue", "location_updates_admin", "exchange", "location_fanout")

	if err := ch.QueueBind("dead_letters", "#", "dlx", false, nil); err != nil {
		return fmt.Errorf("failed to bind dead_letters: %w", err)
	}
	slog.Info("Created binding", "queue", "dead_letters", "exchange", "dlx", "key", "#")

	return nil
}
