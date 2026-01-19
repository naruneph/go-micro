package service

import (
	"crypto/tls"
	"fmt"

	"gopkg.in/gomail.v2"
)

// Message represents an email message
type Message struct {
	From    string
	To      string
	Subject string
	Body    string
}

// MailConfig holds SMTP configuration for the service
type MailConfig struct {
	Domain      string
	Host        string
	Port        int
	Username    string
	Password    string
	Encryption  string
	FromAddress string
	FromName    string
}

// MailService handles email operations
type MailService struct {
	config MailConfig
}

// NewMailService creates a new mail service
func NewMailService(cfg MailConfig) *MailService {
	return &MailService{config: cfg}
}

// SendEmail sends an email message
func (s *MailService) SendEmail(msg Message) error {
	if msg.From == "" {
		msg.From = s.config.FromAddress
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", s.config.FromName, msg.From))
	m.SetHeader("To", msg.To)
	m.SetHeader("Subject", msg.Subject)
	m.SetBody("text/html", msg.Body)

	d := gomail.NewDialer(s.config.Host, s.config.Port, s.config.Username, s.config.Password)

	switch s.config.Encryption {
	case "tls":
		d.TLSConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: false, //nolint:gosec // Secure TLS config
			ServerName:         s.config.Host,
		}
	case "ssl":
		d.SSL = true
	case "none":
		// Development only - InsecureSkipVerify is intentionally true for local SMTP servers
		d.TLSConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true, //nolint:gosec // Intentional for dev/local SMTP
		}
	}

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// Ping checks if the SMTP server is reachable
func (s *MailService) Ping() error {
	d := gomail.NewDialer(s.config.Host, s.config.Port, s.config.Username, s.config.Password)

	closer, err := d.Dial()
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer func() { _ = closer.Close() }()

	return nil
}
