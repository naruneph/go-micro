package publisher

import (
	"context"

	"github.com/naruneph/go-micro/pkg/events"
)

// Publisher handles publishing messages to RabbitMQ
type Publisher struct {
	eventPublisher *events.Publisher
}

// New creates a new Publisher
func New(conn *events.Connection) *Publisher {
	return &Publisher{
		eventPublisher: events.NewPublisher(conn),
	}
}

// PublishLog publishes a log.created event
func (p *Publisher) PublishLog(ctx context.Context, name, data string) error {
	return p.eventPublisher.PublishEvent(ctx, events.RouteGatewayLogCreated, "gateway-service", map[string]any{
		"name": name,
		"data": data,
	})
}

// PublishLogEvent publishes a structured log event
func (p *Publisher) PublishLogEvent(ctx context.Context, name string, data map[string]any) error {
	eventData := map[string]any{
		"name": name,
	}
	for k, v := range data {
		eventData[k] = v
	}
	return p.eventPublisher.PublishEvent(ctx, events.RouteGatewayLogCreated, "gateway-service", eventData)
}

// EmailPayload represents an email message
type EmailPayload struct {
	From    string `json:"from,omitempty"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// PublishEmail publishes an email.requested event
func (p *Publisher) PublishEmail(ctx context.Context, email EmailPayload) error {
	return p.eventPublisher.PublishEvent(ctx, events.RouteGatewayEmailRequested, "gateway-service", map[string]any{
		"from":    email.From,
		"to":      email.To,
		"subject": email.Subject,
		"body":    email.Body,
	})
}
