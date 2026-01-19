package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all service configuration
type Config struct {
	Server   ServerConfig
	Mail     MailConfig
	RabbitMQ RabbitMQConfig
	Logger   LoggerConfig
}

// RabbitMQConfig holds RabbitMQ configuration
type RabbitMQConfig struct {
	URL       string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/"`
	QueueName string `envconfig:"RABBITMQ_QUEUE" default:"mail.notifications"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host            string        `envconfig:"SERVER_HOST" default:"0.0.0.0"`
	Port            int           `envconfig:"SERVER_PORT" default:"8080"`
	ReadTimeout     time.Duration `envconfig:"SERVER_READ_TIMEOUT" default:"10s"`
	WriteTimeout    time.Duration `envconfig:"SERVER_WRITE_TIMEOUT" default:"10s"`
	IdleTimeout     time.Duration `envconfig:"SERVER_IDLE_TIMEOUT" default:"120s"`
	ShutdownTimeout time.Duration `envconfig:"SERVER_SHUTDOWN_TIMEOUT" default:"30s"`
}

// Address returns the server address
func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// MailConfig holds SMTP configuration
type MailConfig struct {
	Domain      string `envconfig:"MAIL_DOMAIN" default:"localhost"`
	Host        string `envconfig:"MAIL_HOST" default:"mailhog"`
	Port        int    `envconfig:"MAIL_PORT" default:"1025"`
	Username    string `envconfig:"MAIL_USERNAME" default:""`
	Password    string `envconfig:"MAIL_PASSWORD" default:""`
	Encryption  string `envconfig:"MAIL_ENCRYPTION" default:"none"`
	FromAddress string `envconfig:"MAIL_FROM_ADDRESS" default:"no-reply@go-micro.com"`
	FromName    string `envconfig:"MAIL_FROM_NAME" default:"Go Micro"`
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level       string `envconfig:"LOG_LEVEL" default:"info"`
	Format      string `envconfig:"LOG_FORMAT" default:"json"`
	Development bool   `envconfig:"LOG_DEVELOPMENT" default:"false"`
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &cfg, nil
}
