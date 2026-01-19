// Package service contains business logic for log operations.
package service

import (
	"context"

	"github.com/naruneph/go-micro/services/logger/internal/repository"
)

// HealthChecker provides health check capabilities.
type HealthChecker interface {
	// CheckHealth verifies all dependencies are available.
	CheckHealth(ctx context.Context) error
}

type healthChecker struct {
	repo repository.LogRepository
}

// NewHealthChecker creates a new HealthChecker instance.
func NewHealthChecker(repo repository.LogRepository) HealthChecker {
	return &healthChecker{repo: repo}
}

// CheckHealth verifies the repository connection is healthy.
func (h *healthChecker) CheckHealth(ctx context.Context) error {
	return h.repo.Ping(ctx)
}
