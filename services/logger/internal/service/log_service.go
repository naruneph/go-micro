package service

import (
	"context"

	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/repository"
)

// LogService defines the interface for log operations.
type LogService interface {
	WriteLog(ctx context.Context, payload domain.LogPayload) error
	GetLogs(ctx context.Context) ([]*domain.LogEntry, error)
}

type logService struct {
	repo repository.LogRepository
}

// NewLogService creates a new log service instance.
func NewLogService(repo repository.LogRepository) LogService {
	return &logService{repo: repo}
}

// WriteLog creates a new log entry from the given payload.
func (s *logService) WriteLog(ctx context.Context, payload domain.LogPayload) error {
	entry := &domain.LogEntry{
		Name: payload.Name,
		Data: payload.Data,
	}
	return s.repo.Insert(ctx, entry)
}

// GetLogs retrieves all log entries.
func (s *logService) GetLogs(ctx context.Context) ([]*domain.LogEntry, error) {
	return s.repo.FindAll(ctx)
}
