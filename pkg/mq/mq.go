package mq

import (
	"context"
	"fmt"
	"ride-hail/pkg/utils"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	Port     string
	Host     string
	UserName string
	Password string
}

func LoadMqConfig() (Config, error) {
	return Config{
		Port:     utils.GetEnv("RABBITMQ_PORT", "5672"),
		Host:     utils.GetEnv("RABBITMQ_HOST", "localhost"),
		UserName: utils.GetEnv("RABBITMQ_USER", "guest"),
		Password: utils.GetEnv("RABBITMQ_PASSWORD", "guest"),
	}, nil
}

func (c Config) Url() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", c.UserName, c.Password, c.Host, c.Port)
}

type Client struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func Connect(config Config) (*amqp.Connection, error) {
	return amqp.Dial(config.Url())
}

func NewClient(conn *amqp.Connection) (*Client, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &Client{
		conn: conn,
		ch:   ch,
	}, nil
}

func (c *Client) Close() error {
	if err := c.ch.Close(); err != nil {
		return err
	}
	return c.conn.Close()
}

func (c *Client) CreateQueue(name string, durable, autoDelete bool) error {
	_, err := c.ch.QueueDeclare(name, durable, autoDelete, false, false, nil)
	return err
}

func (c *Client) CreateQueueWithArgs(name string, durable, autoDelete bool, args amqp.Table) error {
	_, err := c.ch.QueueDeclare(name, durable, autoDelete, false, false, args)
	return err
}

func (c *Client) CreateBinding(name, binding, exchange string) error {
	return c.ch.QueueBind(name, binding, exchange, false, nil)
}

func (c *Client) Send(ctx context.Context, exchange, routingKey string, optinions amqp.Publishing) error {
	return c.ch.PublishWithContext(ctx, exchange, routingKey, true, false, optinions)
}

func (c *Client) Consume(queue, consumer string, autoAck bool) (<-chan amqp.Delivery, error) {
	return c.ch.Consume(queue, consumer, autoAck, false, false, false, nil)
}

func (c *Client) CreateExchange(name, kind string, durable, autoDelete bool) error {
	return c.ch.ExchangeDeclare(
		name,
		kind,
		durable,
		autoDelete,
		false,
		false,
		nil,
	)
}

func (c *Client) SetQos(prefetchCount int) error {
	return c.ch.Qos(prefetchCount, 0, false)
}
