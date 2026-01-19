// Package repository defines data access interfaces for log storage.
package repository

import (
	"context"

	"github.com/naruneph/go-micro/services/logger/internal/domain"
)

// LogRepository defines the interface for log persistence operations.
type LogRepository interface {
	// Insert adds a new log entry to storage.
	Insert(ctx context.Context, entry *domain.LogEntry) error

	// FindAll retrieves all log entries from storage.
	FindAll(ctx context.Context) ([]*domain.LogEntry, error)

	// FindByID retrieves a specific log entry by its ID.
	FindByID(ctx context.Context, id string) (*domain.LogEntry, error)

	// Ping checks if the storage backend is available.
	Ping(ctx context.Context) error
}
