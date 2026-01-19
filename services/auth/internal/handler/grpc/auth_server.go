package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/naruneph/go-micro/api/authv1"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/service"
)

// AuthServer implements the gRPC AuthService
type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	userService service.UserService
	logger      *logger.Logger
}

// NewAuthServer creates a new gRPC auth server
func NewAuthServer(userService service.UserService, log *logger.Logger) *AuthServer {
	return &AuthServer{
		userService: userService,
		logger:      log,
	}
}

// Authenticate validates user credentials
func (s *AuthServer) Authenticate(ctx context.Context, req *authv1.AuthenticateRequest) (*authv1.AuthenticateResponse, error) {
	input := domain.AuthenticateInput{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}

	result, err := s.userService.Authenticate(ctx, input)
	if err != nil {
		return s.handleAuthError(err)
	}

	return &authv1.AuthenticateResponse{
		Success: true,
		Message: result.Message,
		User:    domainUserToProto(result.User),
	}, nil
}

// GetUser retrieves a user by ID
func (s *AuthServer) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.UserResponse, error) {
	user, err := s.userService.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.UserResponse{
		User: domainUserToProto(user),
	}, nil
}

// GetUserByEmail retrieves a user by email
func (s *AuthServer) GetUserByEmail(ctx context.Context, req *authv1.GetUserByEmailRequest) (*authv1.UserResponse, error) {
	user, err := s.userService.GetByEmail(ctx, req.GetEmail())
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.UserResponse{
		User: domainUserToProto(user),
	}, nil
}

// CreateUser creates a new user
func (s *AuthServer) CreateUser(ctx context.Context, req *authv1.CreateUserRequest) (*authv1.UserResponse, error) {
	input := domain.CreateUserInput{
		Email:     req.GetEmail(),
		FirstName: req.GetFirstName(),
		LastName:  req.GetLastName(),
		Password:  req.GetPassword(),
	}

	user, err := s.userService.Create(ctx, input)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.UserResponse{
		User: domainUserToProto(user),
	}, nil
}

// UpdateUser updates an existing user
func (s *AuthServer) UpdateUser(ctx context.Context, req *authv1.UpdateUserRequest) (*authv1.UserResponse, error) {
	input := domain.UpdateUserInput{}

	if req.FirstName != nil {
		input.FirstName = req.FirstName
	}
	if req.LastName != nil {
		input.LastName = req.LastName
	}
	if req.Active != nil {
		input.Active = req.Active
	}

	user, err := s.userService.Update(ctx, req.GetId(), input)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.UserResponse{
		User: domainUserToProto(user),
	}, nil
}

// DeleteUser deletes a user by ID
func (s *AuthServer) DeleteUser(ctx context.Context, req *authv1.DeleteUserRequest) (*authv1.DeleteUserResponse, error) {
	if err := s.userService.Delete(ctx, req.GetId()); err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.DeleteUserResponse{
		Success: true,
	}, nil
}

// ListUsers retrieves all users
func (s *AuthServer) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	users, err := s.userService.GetAll(ctx)
	if err != nil {
		return nil, s.handleError(err)
	}

	protoUsers := make([]*authv1.User, len(users))
	for i, u := range users {
		protoUsers[i] = domainUserToProto(u)
	}

	return &authv1.ListUsersResponse{
		Users: protoUsers,
	}, nil
}

// handleAuthError converts service errors to gRPC auth response
func (s *AuthServer) handleAuthError(err error) (*authv1.AuthenticateResponse, error) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return &authv1.AuthenticateResponse{
			Success: false,
			Message: "invalid email or password",
		}, nil
	case errors.Is(err, service.ErrUserInactive):
		return &authv1.AuthenticateResponse{
			Success: false,
			Message: "user account is inactive",
		}, nil
	default:
		s.logger.Error("authentication error", "error", err)
		return nil, status.Error(codes.Internal, "internal error")
	}
}

// handleError converts service errors to gRPC status errors
func (s *AuthServer) handleError(err error) error {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return status.Error(codes.NotFound, "user not found")
	case errors.Is(err, service.ErrEmailExists):
		return status.Error(codes.AlreadyExists, "user with this email already exists")
	case errors.Is(err, service.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid credentials")
	case errors.Is(err, service.ErrUserInactive):
		return status.Error(codes.PermissionDenied, "user account is inactive")
	default:
		s.logger.Error("service error", "error", err)
		return status.Error(codes.Internal, "internal error")
	}
}

// domainUserToProto converts domain User to protobuf User
func domainUserToProto(u *domain.User) *authv1.User {
	if u == nil {
		return nil
	}

	return &authv1.User{
		Id:        u.ID,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Active:    u.Active,
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}
