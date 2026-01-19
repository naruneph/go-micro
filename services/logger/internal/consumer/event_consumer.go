package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/naruneph/go-micro/pkg/events"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/service"
)

// EventConsumer consumes events from RabbitMQ and logs them
type EventConsumer struct {
	conn       *events.Connection
	logService service.LogService
	logger     *logger.Logger
	queueName  string
}

// NewEventConsumer creates a new EventConsumer
func NewEventConsumer(conn *events.Connection, logService service.LogService, log *logger.Logger, queueName string) *EventConsumer {
	return &EventConsumer{
		conn:       conn,
		logService: logService,
		logger:     log,
		queueName:  queueName,
	}
}

// Start starts consuming events from the queue
// Note: The queue should be bound to the exchange with "#" pattern to receive all events.
func (c *EventConsumer) Start(ctx context.Context) error {
	c.logger.Info("starting event consumer", "queue", c.queueName)

	msgs, err := c.conn.Consume(events.ConsumeConfig{
		QueueName: c.queueName,
	})
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				c.logger.Info("event consumer stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					c.logger.Warn("event consumer channel closed")
					return
				}

				if err := c.handleMessage(ctx, msg.Body); err != nil {
					c.logger.Error("failed to handle message", "error", err)
					_ = msg.Nack(false, true) // Requeue on error
				} else {
					_ = msg.Ack(false)
				}
			}
		}
	}()

	return nil
}

// handleMessage processes a single event message
func (c *EventConsumer) handleMessage(ctx context.Context, body []byte) error {
	var event events.Event
	if err := json.Unmarshal(body, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	c.logger.Debug("received event",
		"event_id", event.ID,
		"event_type", event.Type,
		"source", event.Source,
	)

	// Convert event to log payload based on event type
	payload := c.eventToLogPayload(event)

	if err := c.logService.WriteLog(ctx, payload); err != nil {
		return fmt.Errorf("failed to write event log: %w", err)
	}

	c.logger.Debug("event logged successfully",
		"event_id", event.ID,
		"event_type", event.Type,
	)
	return nil
}

// eventToLogPayload converts an event to a log payload
func (c *EventConsumer) eventToLogPayload(event events.Event) domain.LogPayload {
	// For log.created events, extract the original name and data
	if event.Type == events.EventLogCreated {
		name := "log"
		data := ""

		if n, ok := event.Data["name"].(string); ok {
			name = n
		}
		if d, ok := event.Data["data"].(string); ok {
			data = d
		} else {
			// If data is not a string, serialize the entire event data
			jsonData, _ := json.Marshal(event.Data)
			data = string(jsonData)
		}

		return domain.LogPayload{
			Name: name,
			Data: data,
		}
	}

	// For other events, use event type as name and serialize full event
	return domain.LogPayload{
		Name: fmt.Sprintf("event:%s", event.Type),
		Data: formatEventData(event),
	}
}

// formatEventData converts event data to a string for logging
func formatEventData(event events.Event) string {
	data := map[string]any{
		"event_id":   event.ID,
		"event_type": event.Type,
		"source":     event.Source,
		"timestamp":  event.Timestamp,
		"data":       event.Data,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Sprintf("event_id=%s type=%s source=%s", event.ID, event.Type, event.Source)
	}
	return string(jsonData)
}
