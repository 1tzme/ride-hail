package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"ride-hail/pkg/mq"
	"ride-hail/pkg/uuid"

	amqp "github.com/rabbitmq/amqp091-go"
)

// EventPublisher provides a unified interface for publishing domain events
type EventPublisher struct {
	publisher *mq.Publisher
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(publisher *mq.Publisher) *EventPublisher {
	return &EventPublisher{
		publisher: publisher,
	}
}

// PublishEvent publishes a domain event to the message broker
func (p *EventPublisher) PublishEvent(ctx context.Context, event DomainEvent) error {
	if p.publisher == nil {
		return fmt.Errorf("publisher is not configured")
	}

	body, err := json.Marshal(event.Payload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return p.publisher.Publish(ctx, mq.PublishArgs{
		Exchange: event.Exchange(),
		RouteKey: event.RoutingKey(),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	})
}

// PublishEventSafe publishes an event and logs errors instead of returning them
// This is useful for non-critical event publishing where failures shouldn't block the main flow
func (p *EventPublisher) PublishEventSafe(ctx context.Context, event DomainEvent) {
	if err := p.PublishEvent(ctx, event); err != nil {
		slog.Warn("Failed to publish event",
			slog.String("event_type", event.EventType()),
			slog.String("error", err.Error()),
		)
	}
}

// DomainEvent represents a domain event that can be published
type DomainEvent interface {
	// EventType returns the type of the event
	EventType() string
	// Exchange returns the exchange to publish to
	Exchange() string
	// RoutingKey returns the routing key for the event
	RoutingKey() string
	// Payload returns the event payload
	Payload() interface{}
}

// BaseEvent provides common functionality for domain events
type BaseEvent struct {
	exchange   string
	routingKey string
	eventType  string
	payload    interface{}
}

// NewBaseEvent creates a new base event
func NewBaseEvent(exchange, routingKey, eventType string, payload interface{}) *BaseEvent {
	return &BaseEvent{
		exchange:   exchange,
		routingKey: routingKey,
		eventType:  eventType,
		payload:    payload,
	}
}

func (e *BaseEvent) EventType() string   { return e.eventType }
func (e *BaseEvent) Exchange() string    { return e.exchange }
func (e *BaseEvent) RoutingKey() string  { return e.routingKey }
func (e *BaseEvent) Payload() interface{} { return e.payload }

// StatusChangeEvent represents a status change event
type StatusChangeEvent struct {
	EntityID   uuid.UUID `json:"entity_id"`
	EntityType string    `json:"entity_type"`
	OldStatus  string    `json:"old_status"`
	NewStatus  string    `json:"new_status"`
	Timestamp  string    `json:"timestamp"`
}

// EntityCreatedEvent represents an entity creation event
type EntityCreatedEvent struct {
	EntityID   uuid.UUID              `json:"entity_id"`
	EntityType string                 `json:"entity_type"`
	Attributes map[string]interface{} `json:"attributes"`
	Timestamp  string                 `json:"timestamp"`
}

// OperationCompletedEvent represents a completed operation event
type OperationCompletedEvent struct {
	OperationID   uuid.UUID              `json:"operation_id"`
	OperationType string                 `json:"operation_type"`
	Result        map[string]interface{} `json:"result"`
	Timestamp     string                 `json:"timestamp"`
}
