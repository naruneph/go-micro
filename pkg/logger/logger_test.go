package logger_test

import (
	"testing"

	"github.com/naruneph/go-micro/pkg/logger"
)

func TestLogger_New(t *testing.T) {
	tests := []struct {
		name   string
		config logger.Config
	}{
		{
			name: "json format",
			config: logger.Config{
				Level:  "info",
				Format: "json",
			},
		},
		{
			name: "text format",
			config: logger.Config{
				Level:  "debug",
				Format: "text",
			},
		},
		{
			name: "development mode",
			config: logger.Config{
				Level:       "debug",
				Format:      "json",
				Development: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := logger.New(tt.config)
			if log == nil {
				t.Error("expected logger to be created")
			}
		})
	}
}

func TestLogger_LogLevels(t *testing.T) {
	log := logger.New(logger.Config{
		Level:  "debug",
		Format: "json",
	})

	// These should not panic
	log.Debug("debug message", "key", "value")
	log.Info("info message", "key", "value")
	log.Warn("warn message", "key", "value")
	log.Error("error message", "key", "value")
}

func TestLogger_With(t *testing.T) {
	log := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
	})

	logWithContext := log.With("request_id", "123")
	if logWithContext == nil {
		t.Error("expected logger with context to be created")
	}
}
