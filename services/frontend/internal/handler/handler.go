package handler

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/naruneph/go-micro/pkg/logger"
)

//go:embed templates/*
var templateFS embed.FS

// Handler handles frontend HTTP requests
type Handler struct {
	templates  *template.Template
	gatewayURL string
	logger     *logger.Logger
}

// NewHandler creates a new frontend handler
func NewHandler(gatewayURL string, log *logger.Logger) (*Handler, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.gohtml")
	if err != nil {
		return nil, err
	}

	return &Handler{
		templates:  tmpl,
		gatewayURL: gatewayURL,
		logger:     log,
	}, nil
}

// TemplateData holds data passed to templates
type TemplateData struct {
	GatewayURL string
}

// Health returns service health status
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"success":true,"data":{"service":"frontend","status":"healthy"}}`))
}

// Home renders the home page
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if err := h.templates.ExecuteTemplate(w, "base", TemplateData{GatewayURL: h.gatewayURL}); err != nil {
		h.logger.Error("failed to execute template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
