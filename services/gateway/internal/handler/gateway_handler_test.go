package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/gateway/internal/client"
	"github.com/naruneph/go-micro/services/gateway/internal/publisher"
	"github.com/stretchr/testify/assert"
)

// MockAuthGRPCClient is a mock implementation for testing
type MockAuthGRPCClient struct {
	AuthenticateFn func(ctx context.Context, req client.GRPCAuthRequest) (*client.AuthenticateResult, error)
}

func (m *MockAuthGRPCClient) Authenticate(ctx context.Context, req client.GRPCAuthRequest) (*client.AuthenticateResult, error) {
	if m.AuthenticateFn != nil {
		return m.AuthenticateFn(ctx, req)
	}
	return nil, nil
}

// MockPublisher is a mock implementation for testing
type MockPublisher struct {
	PublishLogFn      func(ctx context.Context, name, data string) error
	PublishLogEventFn func(ctx context.Context, name string, data map[string]any) error
	PublishEmailFn    func(ctx context.Context, email publisher.EmailPayload) error
}

func (m *MockPublisher) PublishLog(ctx context.Context, name, data string) error {
	if m.PublishLogFn != nil {
		return m.PublishLogFn(ctx, name, data)
	}
	return nil
}

func (m *MockPublisher) PublishLogEvent(ctx context.Context, name string, data map[string]any) error {
	if m.PublishLogEventFn != nil {
		return m.PublishLogEventFn(ctx, name, data)
	}
	return nil
}

func (m *MockPublisher) PublishEmail(ctx context.Context, email publisher.EmailPayload) error {
	if m.PublishEmailFn != nil {
		return m.PublishEmailFn(ctx, email)
	}
	return nil
}

func TestGatewayHandler_HandleRequest_InvalidJSON(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.False(t, response["success"].(bool))
}

func TestGatewayHandler_HandleRequest_MissingAction(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := map[string]any{}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGatewayHandler_HandleRequest_InvalidAction(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "invalid",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGatewayHandler_HandleAuth_MissingPayload(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "auth",
		Auth:   nil, // Missing auth payload
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"].(string), "auth payload is required")
}

func TestGatewayHandler_HandleAuth_InvalidEmail(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "auth",
		Auth: &AuthPayload{
			Email:    "invalid-email",
			Password: "password123",
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGatewayHandler_HandleLog_MissingPayload(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "log",
		Log:    nil,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"].(string), "log payload is required")
}

func TestGatewayHandler_HandleLog_InvalidPayload(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "log",
		Log: &LogPayload{
			Name: "", // Missing name
			Data: "test data",
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGatewayHandler_HandleMail_MissingPayload(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "mail",
		Mail:   nil,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"].(string), "mail payload is required")
}

func TestGatewayHandler_HandleMail_InvalidEmail(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "mail",
		Mail: &MailPayload{
			To:      "invalid-email",
			Subject: "Test",
			Body:    "Test body",
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGatewayHandler_HandleMail_MissingSubject(t *testing.T) {
	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	payload := RequestPayload{
		Action: "mail",
		Mail: &MailPayload{
			To:      "test@example.com",
			Subject: "", // Missing subject
			Body:    "Test body",
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleRequest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRequestPayload_Validation(t *testing.T) {
	tests := []struct {
		name        string
		payload     RequestPayload
		expectValid bool
	}{
		{
			name:        "empty action",
			payload:     RequestPayload{Action: ""},
			expectValid: false,
		},
		{
			name:        "valid auth action",
			payload:     RequestPayload{Action: "auth"},
			expectValid: true,
		},
		{
			name:        "valid log action",
			payload:     RequestPayload{Action: "log"},
			expectValid: true,
		},
		{
			name:        "valid mail action",
			payload:     RequestPayload{Action: "mail"},
			expectValid: true,
		},
		{
			name:        "invalid action",
			payload:     RequestPayload{Action: "unknown"},
			expectValid: false,
		},
	}

	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.validator.Validate(tt.payload)
			if tt.expectValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestAuthPayload_Validation(t *testing.T) {
	tests := []struct {
		name        string
		payload     AuthPayload
		expectValid bool
	}{
		{
			name:        "valid payload",
			payload:     AuthPayload{Email: "test@example.com", Password: "password123"},
			expectValid: true,
		},
		{
			name:        "invalid email",
			payload:     AuthPayload{Email: "invalid", Password: "password123"},
			expectValid: false,
		},
		{
			name:        "missing email",
			payload:     AuthPayload{Email: "", Password: "password123"},
			expectValid: false,
		},
		{
			name:        "missing password",
			payload:     AuthPayload{Email: "test@example.com", Password: ""},
			expectValid: false,
		},
	}

	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.validator.Validate(tt.payload)
			if tt.expectValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestLogPayload_Validation(t *testing.T) {
	tests := []struct {
		name        string
		payload     LogPayload
		expectValid bool
	}{
		{
			name:        "valid payload",
			payload:     LogPayload{Name: "test.event", Data: "test data"},
			expectValid: true,
		},
		{
			name:        "missing name",
			payload:     LogPayload{Name: "", Data: "test data"},
			expectValid: false,
		},
		{
			name:        "missing data",
			payload:     LogPayload{Name: "test.event", Data: ""},
			expectValid: false,
		},
	}

	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.validator.Validate(tt.payload)
			if tt.expectValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestMailPayload_Validation(t *testing.T) {
	tests := []struct {
		name        string
		payload     MailPayload
		expectValid bool
	}{
		{
			name:        "valid payload",
			payload:     MailPayload{To: "test@example.com", Subject: "Test", Body: "Body"},
			expectValid: true,
		},
		{
			name:        "valid with from",
			payload:     MailPayload{From: "sender@example.com", To: "test@example.com", Subject: "Test", Body: "Body"},
			expectValid: true,
		},
		{
			name:        "invalid to email",
			payload:     MailPayload{To: "invalid", Subject: "Test", Body: "Body"},
			expectValid: false,
		},
		{
			name:        "missing to",
			payload:     MailPayload{To: "", Subject: "Test", Body: "Body"},
			expectValid: false,
		},
		{
			name:        "missing subject",
			payload:     MailPayload{To: "test@example.com", Subject: "", Body: "Body"},
			expectValid: false,
		},
		{
			name:        "missing body",
			payload:     MailPayload{To: "test@example.com", Subject: "Test", Body: ""},
			expectValid: false,
		},
	}

	handler := NewGatewayHandler(nil, nil, logger.New(logger.Config{Level: "debug"}))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.validator.Validate(tt.payload)
			if tt.expectValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
