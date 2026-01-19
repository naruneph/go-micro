package handler

import (
	"context"
	"net/http"

	"github.com/naruneph/go-micro/pkg/errors"
	"github.com/naruneph/go-micro/pkg/events"
	"github.com/naruneph/go-micro/pkg/httputil"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/pkg/validator"
	"github.com/naruneph/go-micro/services/gateway/internal/client"
	"github.com/naruneph/go-micro/services/gateway/internal/publisher"
)

// GatewayHandler handles gateway HTTP requests
type GatewayHandler struct {
	authGRPCClient *client.AuthGRPCClient
	publisher      *publisher.Publisher
	validator      *validator.Validator
	logger         *logger.Logger
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(authGRPCClient *client.AuthGRPCClient, pub *publisher.Publisher, log *logger.Logger) *GatewayHandler {
	return &GatewayHandler{
		authGRPCClient: authGRPCClient,
		publisher:      pub,
		validator:      validator.New(),
		logger:         log,
	}
}

// RequestPayload represents an incoming gateway request
type RequestPayload struct {
	Action string       `json:"action" validate:"required,oneof=auth log mail"`
	Auth   *AuthPayload `json:"auth,omitempty"`
	Log    *LogPayload  `json:"log,omitempty"`
	Mail   *MailPayload `json:"mail,omitempty"`
}

// AuthPayload represents authentication data in a gateway request
type AuthPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LogPayload represents a log entry in a gateway request
type LogPayload struct {
	Name string `json:"name" validate:"required"`
	Data string `json:"data" validate:"required"`
}

// MailPayload represents email data in a gateway request
type MailPayload struct {
	From    string `json:"from,omitempty"`
	To      string `json:"to" validate:"required,email"`
	Subject string `json:"subject" validate:"required"`
	Body    string `json:"body" validate:"required"`
}

// HandleRequest routes requests to appropriate services
func (h *GatewayHandler) HandleRequest(w http.ResponseWriter, r *http.Request) {
	var payload RequestPayload
	if err := httputil.DecodeJSON(r, &payload); err != nil {
		httputil.Error(w, err)
		return
	}

	if err := h.validator.Validate(payload); err != nil {
		httputil.Error(w, errors.InvalidInput(err.Error()))
		return
	}

	switch payload.Action {
	case "auth":
		h.handleAuth(w, r, payload.Auth)
	case "log":
		h.handleLog(w, r, payload.Log)
	case "mail":
		h.handleMail(w, r, payload.Mail)
	default:
		httputil.Error(w, errors.BadRequest("unknown action: "+payload.Action))
	}
}

func (h *GatewayHandler) handleAuth(w http.ResponseWriter, r *http.Request, auth *AuthPayload) {
	if auth == nil {
		httputil.Error(w, errors.BadRequest("auth payload is required"))
		return
	}

	if err := h.validator.Validate(auth); err != nil {
		httputil.Error(w, errors.InvalidInput(err.Error()))
		return
	}

	h.publishLogEvent(r.Context(), events.RouteGatewayAuthForwarded, map[string]any{
		"email": auth.Email,
	})

	// Use gRPC client for authentication
	result, err := h.authGRPCClient.Authenticate(r.Context(), client.GRPCAuthRequest{
		Email:    auth.Email,
		Password: auth.Password,
	})

	if err != nil {
		h.logger.Error("gRPC authentication request failed", "error", err)
		h.publishLogEvent(r.Context(), events.RouteGatewayServiceError, map[string]any{
			"service": "auth",
			"error":   err.Error(),
		})
		httputil.Error(w, errors.ServiceUnavailable("authentication"))
		return
	}

	if !result.Success {
		httputil.Unauthorized(w, result.Message)
		return
	}

	// Return user data on successful auth
	userData := map[string]any{
		"id":         result.UserID,
		"email":      result.Email,
		"first_name": result.FirstName,
		"last_name":  result.LastName,
		"active":     result.Active,
	}

	httputil.Success(w, http.StatusOK, result.Message, userData)
}

func (h *GatewayHandler) handleLog(w http.ResponseWriter, r *http.Request, log *LogPayload) {
	if log == nil {
		httputil.Error(w, errors.BadRequest("log payload is required"))
		return
	}

	if err := h.validator.Validate(log); err != nil {
		httputil.Error(w, errors.InvalidInput(err.Error()))
		return
	}

	// Publish to RabbitMQ instead of HTTP call
	if err := h.publisher.PublishLog(r.Context(), log.Name, log.Data); err != nil {
		h.logger.Error("failed to publish log", "error", err)
		httputil.InternalError(w, "failed to queue log entry")
		return
	}

	httputil.Success(w, http.StatusOK, "Log entry queued", nil)
}

func (h *GatewayHandler) handleMail(w http.ResponseWriter, r *http.Request, mail *MailPayload) {
	if mail == nil {
		httputil.Error(w, errors.BadRequest("mail payload is required"))
		return
	}

	if err := h.validator.Validate(mail); err != nil {
		httputil.Error(w, errors.InvalidInput(err.Error()))
		return
	}

	h.publishLogEvent(r.Context(), events.RouteGatewayEmailQueued, map[string]any{
		"to":      mail.To,
		"subject": mail.Subject,
	})

	// Publish to RabbitMQ instead of HTTP call
	err := h.publisher.PublishEmail(r.Context(), publisher.EmailPayload{
		From:    mail.From,
		To:      mail.To,
		Subject: mail.Subject,
		Body:    mail.Body,
	})
	if err != nil {
		h.logger.Error("failed to publish email", "error", err)
		h.publishLogEvent(r.Context(), events.RouteGatewayServiceError, map[string]any{
			"service": "mail",
			"error":   err.Error(),
		})
		httputil.InternalError(w, "failed to queue email")
		return
	}

	httputil.Success(w, http.StatusOK, "Email queued", nil)
}

func (h *GatewayHandler) publishLogEvent(ctx context.Context, name string, data map[string]any) {
	if h.publisher == nil {
		return
	}
	if err := h.publisher.PublishLogEvent(ctx, name, data); err != nil {
		h.logger.Warn("failed to publish log event", "event", name, "error", err)
	}
}
