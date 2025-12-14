package services

import (
	"context"
	"log/slog"

	"ride-hail/pkg/mq"
)

// RabbitMQService wraps RabbitMQ client as a Service
type RabbitMQService struct {
	name   string
	client *mq.Client
}

// NewRabbitMQService creates a new RabbitMQ service wrapper
func NewRabbitMQService(name string, client *mq.Client) *RabbitMQService {
	return &RabbitMQService{
		name:   name,
		client: client,
	}
}

func (s *RabbitMQService) Start(ctx context.Context) error {
	slog.Info("RabbitMQ service ready", "service", s.name)
	return nil
}

func (s *RabbitMQService) Stop(ctx context.Context) error {
	slog.Info("RabbitMQ service stopping", "service", s.name)
	return s.client.Close()
}

func (s *RabbitMQService) Name() string {
	return s.name
}
