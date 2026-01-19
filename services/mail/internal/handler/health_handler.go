package handler

import (
	"net/http"

	"github.com/naruneph/go-micro/pkg/httputil"
	"github.com/naruneph/go-micro/services/mail/internal/service"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	mailService *service.MailService
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(mailService *service.MailService) *HealthHandler {
	return &HealthHandler{mailService: mailService}
}

// Health returns the service health status
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	status := "healthy"
	httpStatus := http.StatusOK

	if err := h.mailService.Ping(); err != nil {
		status = "unhealthy"
		httpStatus = http.StatusServiceUnavailable
	}

	httputil.JSON(w, httpStatus, map[string]any{
		"service": "mail",
		"status":  status,
	})
}
