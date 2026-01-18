package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Internal wrapper to link a task with its specific result channel
type publishTask struct {
	args   PublishArgs
	respCh chan error
}

type Publisher struct {
	pool    []*WorkerPublisher
	taskCh  chan publishTask
	closed  atomic.Bool
	wg      sync.WaitGroup
}

type WorkerPublisher struct {
	id      int
	tasks   atomic.Uint64
	channel *amqp.Channel
}

func (wp *WorkerPublisher) Stat() string {
	// Use fmt.Sprintf for correct number-to-string conversion
	return fmt.Sprintf("Worker ID: %d Tasks Processed: %d", wp.id, wp.tasks.Load())
}

type PublishArgs struct {
	Exchange string
	RouteKey string
	Message  amqp.Publishing
}

func NewPublisherPool(conn *amqp.Connection, numWorkers int) (*Publisher, error) {
	p := &Publisher{
		pool:   make([]*WorkerPublisher, numWorkers),
		taskCh: make(chan publishTask),
	}

	for i := 0; i < numWorkers; i++ {
		ch, err := conn.Channel()
		if err != nil {
			return nil, fmt.Errorf("failed to open channel: %w", err)
		}

		worker := &WorkerPublisher{
			id:      i + 1,
			channel: ch,
		}
		p.pool[i] = worker

		// Start the worker loop
		p.wg.Add(1)
		go p.workerLoop(worker)
	}

	return p, nil
}

func (p *Publisher) workerLoop(w *WorkerPublisher) {
	defer p.wg.Done()
	for task := range p.taskCh {
		err := w.channel.Publish(
			task.args.Exchange,
			task.args.RouteKey,
			false, // mandatory
			false, // immediate
			task.args.Message,
		)
		w.tasks.Add(1)

		// Send result back to the specific caller
		task.respCh <- err
	}
}

func (p *Publisher) Publish(ctx context.Context, args PublishArgs) error {
	if p.closed.Load() {
		return fmt.Errorf("publisher is closed")
	}

	// Create a private channel for this specific request
	respCh := make(chan error, 1)
	task := publishTask{
		args:   args,
		respCh: respCh,
	}

	// Push task to the pool
	select {
	case p.taskCh <- task:
	case <-ctx.Done():
		return ctx.Err()
	}

	// Wait for this specific result
	select {
	case err := <-respCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Publisher) Close() error {
	if !p.closed.CompareAndSwap(false, true) {
		return nil
	}

	// Stop accepting new tasks
	close(p.taskCh)

	// Wait for workers to finish current tasks
	p.wg.Wait()

	// Clean up worker channels
	for _, w := range p.pool {
		w.channel.Close()
	}
	return nil
}

// PublishRideStatus publishes a ride status update event to the ride_topic exchange
func (p *Publisher) PublishRideStatus(ctx context.Context, status string, message map[string]interface{}) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return p.Publish(ctx, PublishArgs{
		Exchange: "ride_topic",
		RouteKey: fmt.Sprintf("ride.status.%s", status),
		Message: amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	})
}
