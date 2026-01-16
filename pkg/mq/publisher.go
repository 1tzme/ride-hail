package mq

import (
	"context"
	"fmt"
	"ride-hail/pkg/conc"
	"sync"
	"sync/atomic"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	conn     *amqp.Connection
	pool     *conc.Pool[PublishArgs, error]
	taskCh   chan PublishArgs
	resultCh chan error
	wg       sync.WaitGroup
	closed   atomic.Bool
}

type WorkerPublisher struct {
	id      int
	tasks   int
	Channel *amqp.Channel
}

func (wp *WorkerPublisher) Stat() string {
	return "Worker ID: " + string(rune(wp.id)) + " Tasks Processed: " + string(rune(wp.tasks))
}
func (wp *WorkerPublisher) ID() int {
	return wp.id
}
func (wp *WorkerPublisher) IncrementTasks() {
	wp.tasks++
}
func (wp *WorkerPublisher) Work(task PublishArgs, result chan<- error) {
	err := wp.Channel.Publish(
		task.Exchange, // exchange
		task.RouteKey, // routing key
		false,         // mandatory
		false,         // immediate
		task.Message,
	)
	result <- err
}

func (wp *WorkerPublisher) Close() error {
	return wp.Channel.Close()
}

type PublishArgs struct {
	Exchange string
	RouteKey string
	Message  amqp.Publishing
}

func NewPublisherPool(conn *amqp.Connection) (*Publisher, error) {
	numWorkers := 10
	workers := make([]conc.Worker[PublishArgs, error], numWorkers)
	for i := 0; i < numWorkers; i++ {
		channel, err := conn.Channel()
		if err != nil {
			return nil, err
		}
		workers[i] = &WorkerPublisher{
			id:      i + 1,
			Channel: channel,
		}

	}
	pool := conc.NewWorkerPool(workers)

	pool.Name = "RabbitMQ Publisher Pool"

	pool.Create()

	return &Publisher{
		pool:     pool,
		conn:     conn,
		taskCh:   make(chan PublishArgs),
		resultCh: make(chan error),
		closed:   atomic.Bool{},
	}, nil
}

func (p *Publisher) Start() {
	p.wg.Add(1)
	defer p.wg.Done()
	for task := range p.taskCh {
		p.pool.Work(task, p.resultCh)
	}
	p.pool.Wait()
}

func (p *Publisher) Publish(ctx context.Context, args PublishArgs) error {
	if p.closed.Load() {
		return fmt.Errorf("publisher is closed")
	}
	p.taskCh <- args
	select {
	// need create error handling mechanism
	case err := <-p.resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Publisher) Close() error {
	p.closed.Store(true)
	close(p.taskCh)
	p.wg.Wait()
	close(p.resultCh)
	return p.conn.Close()
}
