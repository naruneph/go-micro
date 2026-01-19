package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/naruneph/go-micro/api/authv1"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/service"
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

func setupTestServer() (*AuthServer, *MockUserService) {
	mockService := new(MockUserService)
	log := logger.New(logger.Config{Level: "debug", Format: "console"})
	server := NewAuthServer(mockService, log)
	return server, mockService
}

func TestAuthServer_Authenticate(t *testing.T) {
	tests := []struct {
		name            string
		request         *authv1.AuthenticateRequest
		setupMock       func(*MockUserService)
		expectSuccess   bool
		expectError     bool
		expectedMessage string
	}{
		{
			name: "successful authentication",
			request: &authv1.AuthenticateRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "test@example.com",
					Password: "password123",
				}).Return(&domain.AuthResponse{
					User: &domain.User{
						ID:        1,
						Email:     "test@example.com",
						FirstName: "John",
						LastName:  "Doe",
						Active:    true,
					},
					Message: "Logged in user test@example.com",
				}, nil)
			},
			expectSuccess:   true,
			expectError:     false,
			expectedMessage: "Logged in user test@example.com",
		},
		{
			name: "invalid credentials",
			request: &authv1.AuthenticateRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "test@example.com",
					Password: "wrongpassword",
				}).Return(nil, service.ErrInvalidCredentials)
			},
			expectSuccess:   false,
			expectError:     false,
			expectedMessage: "invalid email or password",
		},
		{
			name: "user inactive",
			request: &authv1.AuthenticateRequest{
				Email:    "inactive@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Authenticate", mock.Anything, domain.AuthenticateInput{
					Email:    "inactive@example.com",
					Password: "password123",
				}).Return(nil, service.ErrUserInactive)
			},
			expectSuccess:   false,
			expectError:     false,
			expectedMessage: "user account is inactive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.Authenticate(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.expectSuccess, resp.Success)
				assert.Equal(t, tt.expectedMessage, resp.Message)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_GetUser(t *testing.T) {
	tests := []struct {
		name        string
		request     *authv1.GetUserRequest
		setupMock   func(*MockUserService)
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:    "successful get user",
			request: &authv1.GetUserRequest{Id: 1},
			setupMock: func(m *MockUserService) {
				m.On("GetByID", mock.Anything, int64(1)).Return(&domain.User{
					ID:        1,
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
					Active:    true,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil)
			},
			expectError: false,
		},
		{
			name:    "user not found",
			request: &authv1.GetUserRequest{Id: 999},
			setupMock: func(m *MockUserService) {
				m.On("GetByID", mock.Anything, int64(999)).Return(nil, service.ErrUserNotFound)
			},
			expectError: true,
			errorCode:   codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.GetUser(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				st, _ := status.FromError(err)
				assert.Equal(t, tt.errorCode, st.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotNil(t, resp.User)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_GetUserByEmail(t *testing.T) {
	tests := []struct {
		name        string
		request     *authv1.GetUserByEmailRequest
		setupMock   func(*MockUserService)
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:    "successful get user by email",
			request: &authv1.GetUserByEmailRequest{Email: "test@example.com"},
			setupMock: func(m *MockUserService) {
				m.On("GetByEmail", mock.Anything, "test@example.com").Return(&domain.User{
					ID:        1,
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
					Active:    true,
				}, nil)
			},
			expectError: false,
		},
		{
			name:    "user not found",
			request: &authv1.GetUserByEmailRequest{Email: "notfound@example.com"},
			setupMock: func(m *MockUserService) {
				m.On("GetByEmail", mock.Anything, "notfound@example.com").Return(nil, service.ErrUserNotFound)
			},
			expectError: true,
			errorCode:   codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.GetUserByEmail(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				st, _ := status.FromError(err)
				assert.Equal(t, tt.errorCode, st.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotNil(t, resp.User)
				assert.Equal(t, "test@example.com", resp.User.Email)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_CreateUser(t *testing.T) {
	tests := []struct {
		name        string
		request     *authv1.CreateUserRequest
		setupMock   func(*MockUserService)
		expectError bool
		errorCode   codes.Code
	}{
		{
			name: "successful creation",
			request: &authv1.CreateUserRequest{
				Email:     "new@example.com",
				FirstName: "Jane",
				LastName:  "Doe",
				Password:  "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Create", mock.Anything, domain.CreateUserInput{
					Email:     "new@example.com",
					FirstName: "Jane",
					LastName:  "Doe",
					Password:  "password123",
				}).Return(&domain.User{
					ID:        1,
					Email:     "new@example.com",
					FirstName: "Jane",
					LastName:  "Doe",
					Active:    true,
				}, nil)
			},
			expectError: false,
		},
		{
			name: "email already exists",
			request: &authv1.CreateUserRequest{
				Email:     "existing@example.com",
				FirstName: "Jane",
				LastName:  "Doe",
				Password:  "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Create", mock.Anything, domain.CreateUserInput{
					Email:     "existing@example.com",
					FirstName: "Jane",
					LastName:  "Doe",
					Password:  "password123",
				}).Return(nil, service.ErrEmailExists)
			},
			expectError: true,
			errorCode:   codes.AlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.CreateUser(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				st, _ := status.FromError(err)
				assert.Equal(t, tt.errorCode, st.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotNil(t, resp.User)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_UpdateUser(t *testing.T) {
	firstName := "UpdatedName"
	active := false

	tests := []struct {
		name        string
		request     *authv1.UpdateUserRequest
		setupMock   func(*MockUserService)
		expectError bool
		errorCode   codes.Code
	}{
		{
			name: "successful update",
			request: &authv1.UpdateUserRequest{
				Id:        1,
				FirstName: &firstName,
				Active:    &active,
			},
			setupMock: func(m *MockUserService) {
				m.On("Update", mock.Anything, int64(1), mock.AnythingOfType("domain.UpdateUserInput")).
					Return(&domain.User{
						ID:        1,
						Email:     "test@example.com",
						FirstName: "UpdatedName",
						LastName:  "Doe",
						Active:    false,
					}, nil)
			},
			expectError: false,
		},
		{
			name: "user not found",
			request: &authv1.UpdateUserRequest{
				Id:        999,
				FirstName: &firstName,
			},
			setupMock: func(m *MockUserService) {
				m.On("Update", mock.Anything, int64(999), mock.AnythingOfType("domain.UpdateUserInput")).
					Return(nil, service.ErrUserNotFound)
			},
			expectError: true,
			errorCode:   codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.UpdateUser(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				st, _ := status.FromError(err)
				assert.Equal(t, tt.errorCode, st.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.NotNil(t, resp.User)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_DeleteUser(t *testing.T) {
	tests := []struct {
		name        string
		request     *authv1.DeleteUserRequest
		setupMock   func(*MockUserService)
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:    "successful delete",
			request: &authv1.DeleteUserRequest{Id: 1},
			setupMock: func(m *MockUserService) {
				m.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			expectError: false,
		},
		{
			name:    "user not found",
			request: &authv1.DeleteUserRequest{Id: 999},
			setupMock: func(m *MockUserService) {
				m.On("Delete", mock.Anything, int64(999)).Return(service.ErrUserNotFound)
			},
			expectError: true,
			errorCode:   codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.DeleteUser(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				st, _ := status.FromError(err)
				assert.Equal(t, tt.errorCode, st.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.True(t, resp.Success)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthServer_ListUsers(t *testing.T) {
	tests := []struct {
		name          string
		request       *authv1.ListUsersRequest
		setupMock     func(*MockUserService)
		expectError   bool
		expectedCount int
	}{
		{
			name:    "successful list",
			request: &authv1.ListUsersRequest{},
			setupMock: func(m *MockUserService) {
				m.On("GetAll", mock.Anything).Return([]*domain.User{
					{ID: 1, Email: "user1@example.com"},
					{ID: 2, Email: "user2@example.com"},
				}, nil)
			},
			expectError:   false,
			expectedCount: 2,
		},
		{
			name:    "empty list",
			request: &authv1.ListUsersRequest{},
			setupMock: func(m *MockUserService) {
				m.On("GetAll", mock.Anything).Return([]*domain.User{}, nil)
			},
			expectError:   false,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, mockService := setupTestServer()
			tt.setupMock(mockService)

			resp, err := server.ListUsers(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Len(t, resp.Users, tt.expectedCount)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestDomainUserToProto(t *testing.T) {
	t.Run("nil user", func(t *testing.T) {
		result := domainUserToProto(nil)
		assert.Nil(t, result)
	})

	t.Run("valid user", func(t *testing.T) {
		now := time.Now()
		user := &domain.User{
			ID:        1,
			Email:     "test@example.com",
			FirstName: "John",
			LastName:  "Doe",
			Active:    true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		result := domainUserToProto(user)

		assert.NotNil(t, result)
		assert.Equal(t, int64(1), result.Id)
		assert.Equal(t, "test@example.com", result.Email)
		assert.Equal(t, "John", result.FirstName)
		assert.Equal(t, "Doe", result.LastName)
		assert.True(t, result.Active)
		assert.NotNil(t, result.CreatedAt)
		assert.NotNil(t, result.UpdatedAt)
	})
}

func TestAuthServer_handleError(t *testing.T) {
	server, _ := setupTestServer()

	tests := []struct {
		name         string
		err          error
		expectedCode codes.Code
	}{
		{
			name:         "user not found",
			err:          service.ErrUserNotFound,
			expectedCode: codes.NotFound,
		},
		{
			name:         "email exists",
			err:          service.ErrEmailExists,
			expectedCode: codes.AlreadyExists,
		},
		{
			name:         "invalid credentials",
			err:          service.ErrInvalidCredentials,
			expectedCode: codes.Unauthenticated,
		},
		{
			name:         "user inactive",
			err:          service.ErrUserInactive,
			expectedCode: codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := server.handleError(tt.err)
			st, _ := status.FromError(err)
			assert.Equal(t, tt.expectedCode, st.Code())
		})
	}
}
