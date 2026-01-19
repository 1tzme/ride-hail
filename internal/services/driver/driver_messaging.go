package driver

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/events"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/uuid"

	amqp "github.com/rabbitmq/amqp091-go"
)

// publishRideStartedEvent publishes a ride started event to RabbitMQ
func (s *DriverService) publishRideStartedEvent(ctx context.Context, rideID, driverID uuid.UUID, latitude, longitude float64) error {
	now := time.Now().UTC()
	slog.Debug("Driver starting ride", 
		slog.String("ride_id", rideID.String()), 
		slog.String("driver_id", driverID.String()), 
		slog.Float64("latitude", latitude), 
		slog.Float64("longitude", longitude))

	rideStartedEvent := events.RideStartedEvent{
		RideID:    rideID,
		DriverID:  driverID,
		Timestamp: now,
	}
	slog.Debug("Publishing ride started event", slog.Any("event", rideStartedEvent))

	err := s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.status.%s", core.RideStatusInProgress.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        rideStartedEvent.Payload(),
		},
	})
	if err != nil {
		return err
	}
	slog.Debug("Published ride started event", slog.Any("event", rideStartedEvent))
	return nil
}

// publishDriverStatusChangeEvent publishes a driver status change event to RabbitMQ
func (s *DriverService) publishDriverStatusChangeEvent(ctx context.Context, rideID, driverID uuid.UUID, oldStatus, newStatus core.DriverStatus) error {
	now := time.Now().UTC()
	driverStatusEvent := events.RideStatusChangedEvent{
		RideID:    rideID,
		OldStatus: oldStatus.String(),
		NewStatus: newStatus.String(),
		DriverID:  &driverID,
		Timestamp: now,
	}
	slog.Debug("Publishing driver status change event", slog.Any("event", driverStatusEvent))
	
	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "driver_topic",
		RouteKey: fmt.Sprintf("driver.status.%s", driverID.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        driverStatusEvent.Payload(),
		},
	})
}

// publishRideCompletedEvent publishes a ride completed event to RabbitMQ
func (s *DriverService) publishRideCompletedEvent(ctx context.Context, rideID, driverID uuid.UUID, finalFare float64) error {
	now := time.Now().UTC()
	rideCompletedEvent := events.RideCompletedEvent{
		RideID:    rideID,
		DriverID:  driverID,
		FinalFare: finalFare,
		Timestamp: now,
	}
	
	return s.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.status.%s", core.RideStatusCompleted.String()),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        rideCompletedEvent.Payload(),
		},
	})
}
