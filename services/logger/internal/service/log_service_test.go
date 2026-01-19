package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/service"
)

type MockLogRepository struct {
	mock.Mock
}

func (m *MockLogRepository) Insert(ctx context.Context, entry *domain.LogEntry) error {
	args := m.Called(ctx, entry)
	return args.Error(0)
}

func (m *MockLogRepository) FindAll(ctx context.Context) ([]*domain.LogEntry, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.LogEntry), args.Error(1)
}

func (m *MockLogRepository) FindByID(ctx context.Context, id string) (*domain.LogEntry, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.LogEntry), args.Error(1)
}

func (m *MockLogRepository) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestLogService_WriteLog(t *testing.T) {
	tests := []struct {
		name      string
		payload   domain.LogPayload
		setupMock func(*MockLogRepository)
		wantErr   bool
	}{
		{
			name:    "successful write",
			payload: domain.LogPayload{Name: "test", Data: "test data"},
			setupMock: func(m *MockLogRepository) {
				m.On("Insert", mock.Anything, mock.AnythingOfType("*domain.LogEntry")).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "repository error",
			payload: domain.LogPayload{Name: "test", Data: "test data"},
			setupMock: func(m *MockLogRepository) {
				m.On("Insert", mock.Anything, mock.AnythingOfType("*domain.LogEntry")).
					Return(assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockLogRepository)
			tt.setupMock(mockRepo)

			svc := service.NewLogService(mockRepo)
			err := svc.WriteLog(context.Background(), tt.payload)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestLogService_GetLogs(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*MockLogRepository)
		wantLen   int
		wantErr   bool
	}{
		{
			name: "returns logs",
			setupMock: func(m *MockLogRepository) {
				logs := []*domain.LogEntry{
					{ID: "1", Name: "test1"},
					{ID: "2", Name: "test2"},
				}
				m.On("FindAll", mock.Anything).Return(logs, nil)
			},
			wantLen: 2,
			wantErr: false,
		},
		{
			name: "empty results",
			setupMock: func(m *MockLogRepository) {
				m.On("FindAll", mock.Anything).Return([]*domain.LogEntry{}, nil)
			},
			wantLen: 0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockLogRepository)
			tt.setupMock(mockRepo)

			svc := service.NewLogService(mockRepo)
			logs, err := svc.GetLogs(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, logs, tt.wantLen)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}
