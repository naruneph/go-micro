// Package handler provides HTTP handlers for the logger service.
package handler

import (
	"net/http"

	"github.com/naruneph/go-micro/pkg/httputil"
	"github.com/naruneph/go-micro/services/logger/internal/service"
)

// HealthHandler handles health check endpoints.
type HealthHandler struct {
	healthChecker service.HealthChecker
}

// NewHealthHandler creates a new HealthHandler instance.
func NewHealthHandler(healthChecker service.HealthChecker) *HealthHandler {
	return &HealthHandler{healthChecker: healthChecker}
}

// Liveness returns OK if the service is running.
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	httputil.OK(w, map[string]string{"status": "healthy"})
}

// Readiness checks if all dependencies are available.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	if err := h.healthChecker.CheckHealth(r.Context()); err != nil {
		httputil.JSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "not ready",
			"error":  "storage unavailable",
		})
		return
	}

	httputil.OK(w, map[string]string{"status": "ready"})
}
