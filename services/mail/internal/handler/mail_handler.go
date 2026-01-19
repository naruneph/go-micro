package handler

import (
	"encoding/json"
	"net/http"

	"github.com/naruneph/go-micro/pkg/httputil"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/pkg/validator"
	"github.com/naruneph/go-micro/services/mail/internal/service"
)

// MailHandler handles mail HTTP requests
type MailHandler struct {
	mailService *service.MailService
	logger      *logger.Logger
	validator   *validator.Validator
}

// NewMailHandler creates a new mail handler
func NewMailHandler(mailService *service.MailService, log *logger.Logger, val *validator.Validator) *MailHandler {
	return &MailHandler{
		mailService: mailService,
		logger:      log,
		validator:   val,
	}
}

// SendMailRequest represents the request body for sending an email
type SendMailRequest struct {
	From    string `json:"from"`
	To      string `json:"to" validate:"required,email"`
	Subject string `json:"subject" validate:"required"`
	Body    string `json:"body" validate:"required"`
}

// Send handles sending an email
func (h *MailHandler) Send(w http.ResponseWriter, r *http.Request) {
	var req SendMailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("invalid request body", "error", err)
		httputil.BadRequest(w, "invalid request body")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		h.logger.Warn("validation failed", "error", err)
		httputil.BadRequest(w, err.Error())
		return
	}

	msg := service.Message{
		From:    req.From,
		To:      req.To,
		Subject: req.Subject,
		Body:    req.Body,
	}

	if err := h.mailService.SendEmail(msg); err != nil {
		h.logger.Error("failed to send email", "error", err, "to", req.To)
		httputil.InternalError(w, "failed to send email")
		return
	}

	h.logger.Info("email sent successfully", "to", req.To, "subject", req.Subject)
	httputil.Success(w, http.StatusAccepted, "email sent successfully", nil)
}
