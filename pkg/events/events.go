package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Event types used in event.Type field
// These represent the semantic event type, extracted from routing keys.
const (
	// Auth events
	EventUserRegistered    = "user.registered"
	EventUserAuthenticated = "user.authenticated"
	EventUserUpdated       = "user.updated"
	EventUserDeleted       = "user.deleted"

	// Mail events
	EventEmailRequested = "email.requested"
	EventEmailSent      = "email.sent"
	EventEmailFailed    = "email.failed"

	// Logger events
	EventLogCreated = "log.created"

	// Gateway diagnostic events
	EventAuthForwarded = "auth.forwarded"
	EventMailQueued    = "email.queued"
	EventServiceError  = "service.error"
)

// EventTypeFromRoutingKey extracts event type from routing key
// e.g., "auth.user.registered" -> "user.registered"
func EventTypeFromRoutingKey(routingKey string) string {
	parts := strings.Split(routingKey, ".")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1]
	}
	return routingKey
}

// Event represents a domain event
type Event struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Source    string         `json:"source"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

// NewEvent creates a new event
func NewEvent(eventType, source string, data map[string]any) *Event {
	return &Event{
		ID:        generateEventID(),
		Type:      eventType,
		Source:    source,
		Timestamp: time.Now().UTC(),
		Data:      data,
	}
}

// Publisher publishes events to RabbitMQ
type Publisher struct {
	conn *Connection
}

// NewPublisher creates a new event publisher
func NewPublisher(conn *Connection) *Publisher {
	return &Publisher{conn: conn}
}

// Publish publishes an event with a routing key to the events exchange
func (p *Publisher) Publish(ctx context.Context, routingKey string, event *Event) error {
	return p.conn.PublishJSON(ctx, ExchangeEvents, routingKey, event)
}

// PublishEvent creates and publishes an event with a routing key
func (p *Publisher) PublishEvent(ctx context.Context, routingKey, source string, data map[string]any) error {
	// Extract event type from routing key for the event.Type field
	eventType := EventTypeFromRoutingKey(routingKey)
	event := NewEvent(eventType, source, data)
	return p.Publish(ctx, routingKey, event)
}

// Consumer consumes events from RabbitMQ
type Consumer struct {
	conn      *Connection
	queueName string
}

// ConsumerConfig holds consumer configuration
type ConsumerConfig struct {
	QueueName string
}

// NewConsumer creates a new event consumer
func NewConsumer(conn *Connection, cfg ConsumerConfig) (*Consumer, error) {
	return &Consumer{
		conn:      conn,
		queueName: cfg.QueueName,
	}, nil
}

// EventHandler is a function that handles events
type EventHandler func(event *Event) error

// Start starts consuming events
func (c *Consumer) Start(ctx context.Context, handler EventHandler) error {
	msgs, err := c.conn.Consume(ConsumeConfig{
		QueueName: c.queueName,
	})
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}

				var event Event
				if err := json.Unmarshal(msg.Body, &event); err != nil {
					// Nack and requeue on unmarshal error
					_ = msg.Nack(false, true)
					continue
				}

				if err := handler(&event); err != nil {
					// Nack and requeue on handler error
					_ = msg.Nack(false, true)
				} else {
					_ = msg.Ack(false)
				}
			}
		}
	}()

	return nil
}

// generateEventID generates a unique event ID
func generateEventID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
