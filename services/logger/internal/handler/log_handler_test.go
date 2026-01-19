package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/naruneph/go-micro/pkg/validator"
	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/handler"
)

// MockLogService is a mock implementation of LogService
type MockLogService struct {
	mock.Mock
}

func (m *MockLogService) WriteLog(ctx context.Context, payload domain.LogPayload) error {
	args := m.Called(ctx, payload)
	return args.Error(0)
}

func (m *MockLogService) GetLogs(ctx context.Context) ([]*domain.LogEntry, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.LogEntry), args.Error(1)
}

func TestLogHandler_WriteLog(t *testing.T) {
	tests := []struct {
		name       string
		payload    map[string]string
		setupMock  func(*MockLogService)
		wantStatus int
		wantBody   string
	}{
		{
			name:    "valid payload",
			payload: map[string]string{"name": "test", "data": "test data"},
			setupMock: func(m *MockLogService) {
				m.On("WriteLog", mock.Anything, mock.AnythingOfType("domain.LogPayload")).Return(nil)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing name",
			payload:    map[string]string{"data": "test data"},
			setupMock:  func(m *MockLogService) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing data",
			payload:    map[string]string{"name": "test"},
			setupMock:  func(m *MockLogService) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty payload",
			payload:    map[string]string{},
			setupMock:  func(m *MockLogService) {},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockLogService)
			tt.setupMock(mockService)

			h := handler.NewLogHandler(mockService, nil, validator.New())

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/log", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h.WriteLog(rr, req)

			assert.Equal(t, tt.wantStatus, rr.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestLogHandler_GetLogs(t *testing.T) {
	tests := []struct {
		name       string
		setupMock  func(*MockLogService)
		wantStatus int
		wantCount  int
	}{
		{
			name: "returns logs",
			setupMock: func(m *MockLogService) {
				logs := []*domain.LogEntry{
					{ID: "1", Name: "test1", Data: "data1"},
					{ID: "2", Name: "test2", Data: "data2"},
				}
				m.On("GetLogs", mock.Anything).Return(logs, nil)
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name: "returns empty array",
			setupMock: func(m *MockLogService) {
				m.On("GetLogs", mock.Anything).Return([]*domain.LogEntry{}, nil)
			},
			wantStatus: http.StatusOK,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockLogService)
			tt.setupMock(mockService)

			h := handler.NewLogHandler(mockService, nil, validator.New())

			req := httptest.NewRequest(http.MethodGet, "/api/v1/logs", nil)
			rr := httptest.NewRecorder()

			h.GetLogs(rr, req)

			assert.Equal(t, tt.wantStatus, rr.Code)
			mockService.AssertExpectations(t)
		})
	}
}
