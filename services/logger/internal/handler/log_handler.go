package handler

import (
	"errors"
	"net/http"

	"github.com/naruneph/go-micro/pkg/httputil"
	applogger "github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/pkg/validator"
	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/repository"
	"github.com/naruneph/go-micro/services/logger/internal/service"
)

// LogHandler handles HTTP requests for logging operations.
type LogHandler struct {
	logService service.LogService
	logger     *applogger.Logger
	validator  *validator.Validator
}

// NewLogHandler creates a new LogHandler instance.
func NewLogHandler(logService service.LogService, logger *applogger.Logger, val *validator.Validator) *LogHandler {
	return &LogHandler{
		logService: logService,
		logger:     logger,
		validator:  val,
	}
}

// WriteLog handles POST requests to create a new log entry.
func (h *LogHandler) WriteLog(w http.ResponseWriter, r *http.Request) {
	var payload domain.LogPayload
	if err := httputil.DecodeJSON(r, &payload); err != nil {
		h.logger.Error("failed to decode request body", "error", err)
		httputil.BadRequest(w, "invalid request body")
		return
	}

	if err := h.validator.Validate(payload); err != nil {
		httputil.BadRequest(w, err.Error())
		return
	}

	if err := h.logService.WriteLog(r.Context(), payload); err != nil {
		h.logger.Error("failed to write log", "error", err)
		httputil.InternalError(w, "failed to write log")
		return
	}

	httputil.Created(w, "log entry created")
}

// GetLogs handles GET requests to retrieve all log entries.
func (h *LogHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := h.logService.GetLogs(r.Context())
	if err != nil {
		h.logger.Error("failed to get logs", "error", err)
		if errors.Is(err, repository.ErrNotFound) {
			httputil.OK(w, []domain.LogEntry{})
			return
		}
		httputil.InternalError(w, "failed to get logs")
		return
	}

	httputil.OK(w, logs)
}
