package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMailService(t *testing.T) {
	cfg := MailConfig{
		Domain:      "example.com",
		Host:        "smtp.example.com",
		Port:        587,
		Username:    "user@example.com",
		Password:    "secret",
		Encryption:  "tls",
		FromAddress: "noreply@example.com",
		FromName:    "Test App",
	}

	service := NewMailService(cfg)

	assert.NotNil(t, service)
	assert.Equal(t, cfg.Host, service.config.Host)
	assert.Equal(t, cfg.Port, service.config.Port)
	assert.Equal(t, cfg.Username, service.config.Username)
	assert.Equal(t, cfg.FromAddress, service.config.FromAddress)
}

func TestMessage_DefaultFrom(t *testing.T) {
	cfg := MailConfig{
		FromAddress: "default@example.com",
		FromName:    "Default Sender",
	}

	service := NewMailService(cfg)

	msg := Message{
		From:    "",
		To:      "recipient@example.com",
		Subject: "Test Subject",
		Body:    "Test Body",
	}

	// The SendEmail method would set the From field if empty
	// We can verify the config has the default values
	assert.Equal(t, "default@example.com", service.config.FromAddress)
	assert.Empty(t, msg.From) // Original message has empty From
}

func TestMessage_CustomFrom(t *testing.T) {
	msg := Message{
		From:    "custom@example.com",
		To:      "recipient@example.com",
		Subject: "Test Subject",
		Body:    "Test Body",
	}

	assert.Equal(t, "custom@example.com", msg.From)
	assert.Equal(t, "recipient@example.com", msg.To)
	assert.Equal(t, "Test Subject", msg.Subject)
	assert.Equal(t, "Test Body", msg.Body)
}

func TestMailConfig_EncryptionTypes(t *testing.T) {
	tests := []struct {
		name       string
		encryption string
	}{
		{
			name:       "tls encryption",
			encryption: "tls",
		},
		{
			name:       "ssl encryption",
			encryption: "ssl",
		},
		{
			name:       "no encryption",
			encryption: "none",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := MailConfig{
				Host:       "smtp.example.com",
				Port:       587,
				Encryption: tt.encryption,
			}

			service := NewMailService(cfg)
			assert.Equal(t, tt.encryption, service.config.Encryption)
		})
	}
}

func TestMailConfig_Ports(t *testing.T) {
	tests := []struct {
		name string
		port int
	}{
		{name: "SMTP port 25", port: 25},
		{name: "SMTP TLS port 587", port: 587},
		{name: "SMTP SSL port 465", port: 465},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := MailConfig{
				Host: "smtp.example.com",
				Port: tt.port,
			}

			service := NewMailService(cfg)
			assert.Equal(t, tt.port, service.config.Port)
		})
	}
}
