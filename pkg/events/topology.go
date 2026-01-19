package events

import "fmt"

// TopologyConfig defines queue bindings for setup
type TopologyConfig struct {
	// Queues maps queue names to their binding patterns
	Queues map[string][]string
}

// DefaultTopology returns the default topology configuration
func DefaultTopology() TopologyConfig {
	return TopologyConfig{
		Queues: map[string][]string{
			QueueLogsAll:           {BindingAll},
			QueueMailNotifications: {BindingAuthUser, BindingEmailRequested},
		},
	}
}

// SetupTopology declares the events exchange, dead letter exchange, queues, and bindings
func (c *Connection) SetupTopology() error {
	return c.SetupTopologyWithConfig(DefaultTopology())
}

// SetupTopologyWithConfig declares exchanges, queues, and bindings using provided config
func (c *Connection) SetupTopologyWithConfig(cfg TopologyConfig) error {
	// Declare dead letter exchange first
	if err := c.declareExchange(ExchangeDLX, "topic"); err != nil {
		return fmt.Errorf("failed to declare DLX exchange: %w", err)
	}

	// Declare dead letter queue and bind to DLX
	if _, err := c.channel.QueueDeclare(
		QueueDLQ,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	); err != nil {
		return fmt.Errorf("failed to declare DLQ: %w", err)
	}

	if err := c.channel.QueueBind(QueueDLQ, "#", ExchangeDLX, false, nil); err != nil {
		return fmt.Errorf("failed to bind DLQ: %w", err)
	}

	// Declare main events exchange
	if err := c.declareExchange(ExchangeEvents, "topic"); err != nil {
		return fmt.Errorf("failed to declare events exchange: %w", err)
	}

	// Declare queues and their bindings
	for queueName, bindings := range cfg.Queues {
		// Declare queue with dead letter exchange
		if _, err := c.channel.QueueDeclare(
			queueName,
			true,  // durable
			false, // auto-delete
			false, // exclusive
			false, // no-wait
			map[string]any{
				"x-dead-letter-exchange": ExchangeDLX,
			},
		); err != nil {
			return fmt.Errorf("failed to declare queue %s: %w", queueName, err)
		}

		// Bind queue to exchange with each pattern
		for _, binding := range bindings {
			if err := c.channel.QueueBind(
				queueName,
				binding,
				ExchangeEvents,
				false,
				nil,
			); err != nil {
				return fmt.Errorf("failed to bind queue %s with pattern %s: %w", queueName, binding, err)
			}
		}
	}

	return nil
}

// declareExchange declares an exchange
func (c *Connection) declareExchange(name, kind string) error {
	return c.channel.ExchangeDeclare(
		name,  // name
		kind,  // type: direct, fanout, topic, headers
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
}
