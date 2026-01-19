package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Connection wraps an AMQP connection with reconnection logic
type Connection struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	url     string
}

// RetryCallback is called on each retry attempt with attempt number and error
type RetryCallback func(attempt int, err error)

// ConnectionConfig holds RabbitMQ connection configuration
type ConnectionConfig struct {
	URL        string
	MaxRetries int
	RetryDelay time.Duration
	OnRetry    RetryCallback // Optional callback for logging retries
}

// NewConnection creates a new RabbitMQ connection with retry logic
func NewConnection(cfg ConnectionConfig) (*Connection, error) {
	maxRetries := cfg.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 1 // Default: single attempt (no retry)
	}

	retryDelay := cfg.RetryDelay
	if retryDelay <= 0 {
		retryDelay = 2 * time.Second
	}

	var conn *amqp.Connection
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		conn, err = amqp.Dial(cfg.URL)
		if err == nil {
			break
		}

		if attempt < maxRetries {
			if cfg.OnRetry != nil {
				cfg.OnRetry(attempt, err)
			}
			time.Sleep(retryDelay)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ after %d attempts: %w", maxRetries, err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return &Connection{
		conn:    conn,
		channel: channel,
		url:     cfg.URL,
	}, nil
}

// Close closes the connection and channel
func (c *Connection) Close() error {
	var err error
	if c.channel != nil {
		err = c.channel.Close()
	}
	if c.conn != nil {
		if closeErr := c.conn.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return err
}

// Publish publishes a message to an exchange with a routing key
func (c *Connection) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return c.channel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

// PublishJSON publishes a JSON-encoded message
func (c *Connection) PublishJSON(ctx context.Context, exchange, routingKey string, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return c.Publish(ctx, exchange, routingKey, body)
}

// ConsumeConfig holds consumer configuration
type ConsumeConfig struct {
	QueueName   string
	ConsumerTag string
	AutoAck     bool
	Exclusive   bool
	NoLocal     bool
	NoWait      bool
	Args        amqp.Table
}

// Consume starts consuming messages from a queue
func (c *Connection) Consume(cfg ConsumeConfig) (<-chan amqp.Delivery, error) {
	// Set QoS - process one message at a time
	if err := c.channel.Qos(1, 0, false); err != nil {
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := c.channel.Consume(
		cfg.QueueName,
		cfg.ConsumerTag,
		cfg.AutoAck,
		cfg.Exclusive,
		cfg.NoLocal,
		cfg.NoWait,
		cfg.Args,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start consuming: %w", err)
	}

	return msgs, nil
}

// Channel returns the underlying AMQP channel for advanced use cases
func (c *Connection) Channel() *amqp.Channel {
	return c.channel
}
