package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserService is a mock implementation of UserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Authenticate(ctx context.Context, input domain.AuthenticateInput) (*domain.AuthResponse, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *MockUserService) Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) GetAll(ctx context.Context) ([]*domain.User, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

func (m *MockUserService) Update(ctx context.Context, id int64, input domain.UpdateUserInput) (*domain.User, error) {
	args := m.Called(ctx, id, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserService) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) ResetPassword(ctx context.Context, id int64, newPassword string) error {
	args := m.Called(ctx, id, newPassword)
	return args.Error(0)
}

func setupTestHandler() (*UserHandler, *MockUserService) {
	mockService := new(MockUserService)
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	handler := NewUserHandler(mockService, log)
	return handler, mockService
}

func TestUserHandler_Authenticate(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    any
		setupMock      func(*MockUserService)
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "successful authentication",
			requestBody: domain.AuthenticateInput{
				Email:    "test@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "test@example.com",
					Password: "password123",
				}).Return(&domain.AuthResponse{
					User:    &domain.User{ID: 1, Email: "test@example.com"},
					Message: "Logged in user test@example.com",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name: "invalid credentials",
			requestBody: domain.AuthenticateInput{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "test@example.com",
					Password: "wrongpassword",
				}).Return(nil, service.ErrInvalidCredentials)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
		{
			name: "user inactive",
			requestBody: domain.AuthenticateInput{
				Email:    "inactive@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "inactive@example.com",
					Password: "password123",
				}).Return(nil, service.ErrUserInactive)
			},
			expectedStatus: http.StatusForbidden,
			expectedError:  true,
		},
		{
			name:           "invalid json body",
			requestBody:    "invalid json",
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "missing required fields",
			requestBody: map[string]string{
				"email": "test@example.com",
			},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			var body []byte
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/authenticate", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Authenticate(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]any
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedError {
				assert.False(t, response["success"].(bool))
			} else {
				assert.True(t, response["success"].(bool))
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    any
		setupMock      func(*MockUserService)
		expectedStatus int
		expectedError  bool
	}{
		{
			name: "successful creation",
			requestBody: domain.CreateUserInput{
				Email:     "new@example.com",
				FirstName: "John",
				LastName:  "Doe",
				Password:  "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Create", mock.Anything, domain.CreateUserInput{
					Email:     "new@example.com",
					FirstName: "John",
					LastName:  "Doe",
					Password:  "password123",
				}).Return(&domain.User{
					ID:        1,
					Email:     "new@example.com",
					FirstName: "John",
					LastName:  "Doe",
				}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedError:  false,
		},
		{
			name: "email already exists",
			requestBody: domain.CreateUserInput{
				Email:     "existing@example.com",
				FirstName: "John",
				LastName:  "Doe",
				Password:  "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Create", mock.Anything, domain.CreateUserInput{
					Email:     "existing@example.com",
					FirstName: "John",
					LastName:  "Doe",
					Password:  "password123",
				}).Return(nil, service.ErrEmailExists)
			},
			expectedStatus: http.StatusConflict,
			expectedError:  true,
		},
		{
			name: "invalid email format",
			requestBody: map[string]string{
				"email":      "invalid-email",
				"first_name": "John",
				"last_name":  "Doe",
				"password":   "password123",
			},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name: "password too short",
			requestBody: map[string]string{
				"email":      "test@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"password":   "short",
			},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Create(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]any
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedError {
				assert.False(t, response["success"].(bool))
			} else {
				assert.True(t, response["success"].(bool))
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		setupMock      func(*MockUserService)
		expectedStatus int
		expectedError  bool
	}{
		{
			name:   "successful get",
			userID: "1",
			setupMock: func(m *MockUserService) {
				m.On("GetByID", mock.Anything, int64(1)).Return(&domain.User{
					ID:        1,
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:   "user not found",
			userID: "999",
			setupMock: func(m *MockUserService) {
				m.On("GetByID", mock.Anything, int64(999)).Return(nil, service.ErrUserNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  true,
		},
		{
			name:           "invalid id format",
			userID:         "abc",
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			w := httptest.NewRecorder()

			// Setup chi context with URL param
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.userID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.GetByID(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if w.Code != http.StatusNoContent {
				var response map[string]any
				json.Unmarshal(w.Body.Bytes(), &response)

				if tt.expectedError {
					assert.False(t, response["success"].(bool))
				} else {
					assert.True(t, response["success"].(bool))
				}
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		setupMock      func(*MockUserService)
		expectedStatus int
		expectedError  bool
		expectedCount  int
	}{
		{
			name: "successful get all",
			setupMock: func(m *MockUserService) {
				m.On("GetAll", mock.Anything).Return([]*domain.User{
					{ID: 1, Email: "user1@example.com"},
					{ID: 2, Email: "user2@example.com"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
			expectedCount:  2,
		},
		{
			name: "empty list",
			setupMock: func(m *MockUserService) {
				m.On("GetAll", mock.Anything).Return([]*domain.User{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			req := httptest.NewRequest(http.MethodGet, "/users", nil)
			w := httptest.NewRecorder()

			handler.GetAll(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]any
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedError {
				assert.False(t, response["success"].(bool))
			} else {
				assert.True(t, response["success"].(bool))
				if data, ok := response["data"].([]any); ok {
					assert.Len(t, data, tt.expectedCount)
				}
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Update(t *testing.T) {
	firstName := "Jane"
	lastName := "Smith"

	tests := []struct {
		name           string
		userID         string
		requestBody    any
		setupMock      func(*MockUserService)
		expectedStatus int
		expectedError  bool
	}{
		{
			name:   "successful update",
			userID: "1",
			requestBody: domain.UpdateUserInput{
				FirstName: &firstName,
				LastName:  &lastName,
			},
			setupMock: func(m *MockUserService) {
				m.On("Update", mock.Anything, int64(1), mock.AnythingOfType("domain.UpdateUserInput")).
					Return(&domain.User{
						ID:        1,
						Email:     "test@example.com",
						FirstName: "Jane",
						LastName:  "Smith",
					}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:   "user not found",
			userID: "999",
			requestBody: domain.UpdateUserInput{
				FirstName: &firstName,
			},
			setupMock: func(m *MockUserService) {
				m.On("Update", mock.Anything, int64(999), mock.AnythingOfType("domain.UpdateUserInput")).
					Return(nil, service.ErrUserNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  true,
		},
		{
			name:           "invalid id format",
			userID:         "invalid",
			requestBody:    domain.UpdateUserInput{},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPut, "/users/"+tt.userID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.userID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.Update(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]any
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedError {
				assert.False(t, response["success"].(bool))
			} else {
				assert.True(t, response["success"].(bool))
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		setupMock      func(*MockUserService)
		expectedStatus int
	}{
		{
			name:   "successful delete",
			userID: "1",
			setupMock: func(m *MockUserService) {
				m.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name:   "user not found",
			userID: "999",
			setupMock: func(m *MockUserService) {
				m.On("Delete", mock.Anything, int64(999)).Return(service.ErrUserNotFound)
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid id format",
			userID:         "invalid",
			setupMock:      func(m *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockService := setupTestHandler()
			tt.setupMock(mockService)

			req := httptest.NewRequest(http.MethodDelete, "/users/"+tt.userID, nil)
			w := httptest.NewRecorder()

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.userID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			handler.Delete(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_handleServiceError(t *testing.T) {
	handler, _ := setupTestHandler()

	tests := []struct {
		name           string
		err            error
		expectedStatus int
	}{
		{
			name:           "invalid credentials",
			err:            service.ErrInvalidCredentials,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "user not found",
			err:            service.ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "user inactive",
			err:            service.ErrUserInactive,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "email exists",
			err:            service.ErrEmailExists,
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.handleServiceError(w, tt.err)
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
