package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/naruneph/go-micro/pkg/events"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/mail/internal/service"
)

// MailConsumer consumes email-related events from RabbitMQ
type MailConsumer struct {
	conn           *events.Connection
	mailService    *service.MailService
	eventPublisher *events.Publisher
	logger         *logger.Logger
	queueName      string
}

// New creates a new MailConsumer
func New(conn *events.Connection, mailService *service.MailService, eventPublisher *events.Publisher, log *logger.Logger, queueName string) *MailConsumer {
	return &MailConsumer{
		conn:           conn,
		mailService:    mailService,
		eventPublisher: eventPublisher,
		logger:         log,
		queueName:      queueName,
	}
}

// Start starts consuming events from the queue
// Note: The queue should be bound to the exchange with appropriate routing patterns
// (e.g., "*.email.requested", "auth.user.*") so only relevant events are received.
func (c *MailConsumer) Start(ctx context.Context) error {
	c.logger.Info("starting mail consumer", "queue", c.queueName)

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
				c.logger.Info("mail consumer stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					c.logger.Warn("mail consumer channel closed")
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

// handleMessage processes incoming events based on their type
func (c *MailConsumer) handleMessage(ctx context.Context, data []byte) error {
	var event events.Event
	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	c.logger.Info("received event",
		"event_id", event.ID,
		"event_type", event.Type,
		"source", event.Source,
	)

	switch event.Type {
	case events.EventEmailRequested:
		return c.handleEmailRequested(ctx, &event)
	case events.EventUserRegistered:
		return c.handleUserRegistered(&event)
	case events.EventUserAuthenticated:
		return c.handleUserAuthenticated(&event)
	case events.EventUserUpdated:
		return c.handleUserUpdated(&event)
	case events.EventUserDeleted:
		return c.handleUserDeleted(&event)
	default:
		c.logger.Info("ignoring unhandled event type", "type", event.Type)
		return nil
	}
}

// handleEmailRequested processes email.requested events
func (c *MailConsumer) handleEmailRequested(ctx context.Context, event *events.Event) error {
	to, _ := event.Data["to"].(string)
	subject, _ := event.Data["subject"].(string)
	body, _ := event.Data["body"].(string)

	if to == "" || subject == "" {
		c.logger.Warn("invalid email.requested event: missing required fields",
			"event_id", event.ID,
		)
		return nil // Don't requeue invalid events
	}

	msg := service.Message{
		To:      to,
		Subject: subject,
		Body:    body,
	}

	if err := c.mailService.SendEmail(msg); err != nil {
		c.logger.Error("failed to send email", "error", err, "to", to)

		// Publish email.failed event
		c.publishEvent(ctx, events.RouteMailEmailFailed, map[string]any{
			"to":      to,
			"subject": subject,
			"error":   err.Error(),
		})

		return fmt.Errorf("failed to send email: %w", err)
	}

	c.logger.Info("email sent successfully", "to", to, "subject", subject)

	// Publish email.sent event
	c.publishEvent(ctx, events.RouteMailEmailSent, map[string]any{
		"to":      to,
		"subject": subject,
	})

	return nil
}

// handleUserRegistered processes user.registered events to send welcome emails
func (c *MailConsumer) handleUserRegistered(event *events.Event) error {
	email, _ := event.Data["email"].(string)
	firstName, _ := event.Data["first_name"].(string)

	if email == "" {
		c.logger.Warn("invalid user.registered event: missing email",
			"event_id", event.ID,
		)
		return nil
	}

	msg := service.Message{
		To:      email,
		Subject: "Welcome to Go Micro!",
		Body:    fmt.Sprintf("Hello %s,\n\nWelcome to Go Micro! Your account has been created successfully.\n\nBest regards,\nThe Go Micro Team", firstName),
	}

	if err := c.mailService.SendEmail(msg); err != nil {
		c.logger.Error("failed to send welcome email", "error", err, "to", email)
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	c.logger.Info("welcome email sent", "to", email)
	return nil
}

// handleUserUpdated processes user.updated events to send profile update confirmation
func (c *MailConsumer) handleUserUpdated(event *events.Event) error {
	email, _ := event.Data["email"].(string)
	firstName, _ := event.Data["first_name"].(string)

	if email == "" {
		c.logger.Warn("invalid user.updated event: missing email",
			"event_id", event.ID,
		)
		return nil
	}

	msg := service.Message{
		To:      email,
		Subject: "Your Profile Has Been Updated",
		Body:    fmt.Sprintf("Hello %s,\n\nYour profile information has been updated successfully.\n\nIf you did not make this change, please contact support immediately.\n\nBest regards,\nThe Go Micro Team", firstName),
	}

	if err := c.mailService.SendEmail(msg); err != nil {
		c.logger.Error("failed to send profile update email", "error", err, "to", email)
		return fmt.Errorf("failed to send profile update email: %w", err)
	}

	c.logger.Info("profile update email sent", "to", email)
	return nil
}

// handleUserDeleted processes user.deleted events to send account deletion confirmation
func (c *MailConsumer) handleUserDeleted(event *events.Event) error {
	email, _ := event.Data["email"].(string)

	if email == "" {
		c.logger.Warn("invalid user.deleted event: missing email",
			"event_id", event.ID,
		)
		return nil
	}

	msg := service.Message{
		To:      email,
		Subject: "Your Account Has Been Deleted",
		Body:    "Hello,\n\nYour account has been successfully deleted from Go Micro.\n\nWe're sorry to see you go. If you change your mind, you're always welcome to create a new account.\n\nBest regards,\nThe Go Micro Team",
	}

	if err := c.mailService.SendEmail(msg); err != nil {
		c.logger.Error("failed to send account deletion email", "error", err, "to", email)
		return fmt.Errorf("failed to send account deletion email: %w", err)
	}

	c.logger.Info("account deletion email sent", "to", email)
	return nil
}

// handleUserAuthenticated processes user.authenticated events to send authentication confirmation
func (c *MailConsumer) handleUserAuthenticated(event *events.Event) error {
	email, _ := event.Data["email"].(string)
	firstName, _ := event.Data["first_name"].(string)

	if email == "" {
		c.logger.Warn("invalid user.authenticated event: missing email",
			"event_id", event.ID,
		)
		return nil
	}

	msg := service.Message{
		To:      email,
		Subject: "New Login to Your Account",
		Body:    fmt.Sprintf("Hello %s,\n\nWe noticed a new login to your account\n\nIf you did not make this, please contact support immediately.\n\nBest regards,\nThe Go Micro Team", firstName),
	}

	if err := c.mailService.SendEmail(msg); err != nil {
		c.logger.Error("failed to send authentication email", "error", err, "to", email)
		return fmt.Errorf("failed to send authentication email: %w", err)
	}

	c.logger.Info("authentication email sent", "to", email)
	return nil
}

// publishEvent publishes an event if the publisher is available
func (c *MailConsumer) publishEvent(ctx context.Context, routingKey string, data map[string]any) {
	if c.eventPublisher == nil {
		return
	}
	if err := c.eventPublisher.PublishEvent(ctx, routingKey, "mail-service", data); err != nil {
		c.logger.Warn("failed to publish event", "routing_key", routingKey, "error", err)
	}
}
