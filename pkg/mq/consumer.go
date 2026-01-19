package mq

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/rabbitmq/amqp091-go"
)

func Listen(
	ctx context.Context,
	conn *amqp091.Connection,
	queue string,
	workers int,
	prefetch int,
	handler func(context.Context, amqp091.Delivery) error,
) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel (%s): %w", queue, err)
	}
	defer ch.Close()

	if err := ch.Qos(prefetch, 0, false); err != nil {
		return fmt.Errorf("set QoS (%s): %w", queue, err)
	}

	msgs, err := ch.Consume(
		queue,
		"",    // consumer tag
		false, // autoAck
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume (%s): %w", queue, err)
	}

	jobs := make(chan amqp091.Delivery, workers*2)

	var wg sync.WaitGroup

	// workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for msg := range jobs {
				if err := handler(ctx, msg); err != nil {
					slog.Error(
						"handler failed",
						slog.String("queue", queue),
						slog.Int("worker", id),
						slog.String("error", err.Error()),
					)
					_ = msg.Nack(false, true)
					continue
				}
				_ = msg.Ack(false)
			}
		}(i)
	}

	// dispatcher
	for {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return ctx.Err()

		case msg, ok := <-msgs:
			if !ok {
				close(jobs)
				wg.Wait()
				return nil
			}
			jobs <- msg
		}
	}
}
