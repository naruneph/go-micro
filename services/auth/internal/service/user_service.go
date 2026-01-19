package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/naruneph/go-micro/pkg/events"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/repository"
)

// UserService defines the interface for user business logic
type UserService interface {
	Authenticate(ctx context.Context, input domain.AuthenticateInput) (*domain.AuthResponse, error)
	Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetAll(ctx context.Context) ([]*domain.User, error)
	Update(ctx context.Context, id int64, input domain.UpdateUserInput) (*domain.User, error)
	Delete(ctx context.Context, id int64) error
	ResetPassword(ctx context.Context, id int64, newPassword string) error
}

type userService struct {
	repo      repository.UserRepository
	logger    *logger.Logger
	publisher *events.Publisher
}

// NewUserService creates a new user service instance
func NewUserService(repo repository.UserRepository, log *logger.Logger, publisher *events.Publisher) UserService {
	return &userService{
		repo:      repo,
		logger:    log,
		publisher: publisher,
	}
}

// Authenticate validates user credentials and returns an auth response.
func (s *userService) Authenticate(ctx context.Context, input domain.AuthenticateInput) (*domain.AuthResponse, error) {
	user, err := s.repo.GetByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Warn("authentication failed: user not found", "email", input.Email)
			return nil, ErrInvalidCredentials
		}
		s.logger.Error("failed to get user by email", "error", err)
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	if !user.Active {
		s.logger.Warn("authentication failed: user inactive", "user_id", user.ID)
		return nil, ErrUserInactive
	}

	if !user.CheckPassword(input.Password) {
		s.logger.Warn("authentication failed: invalid password", "user_id", user.ID)
		return nil, ErrInvalidCredentials
	}

	s.logger.Info("user authenticated successfully", "user_id", user.ID)

	// Publish user.authenticated event
	s.publishEvent(ctx, events.RouteAuthUserAuthenticated, map[string]any{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})

	return &domain.AuthResponse{
		User:    user,
		Message: fmt.Sprintf("Logged in user %s", user.Email),
	}, nil
}

// Create registers a new user with the provided input.
func (s *userService) Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	user := &domain.User{
		Email:     input.Email,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Active:    true,
	}

	if err := user.SetPassword(input.Password); err != nil {
		s.logger.Error("failed to hash password", "error", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.repo.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ErrEmailExists
		}
		s.logger.Error("failed to create user", "error", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.Info("user created successfully", "user_id", user.ID)

	// Publish user.registered event
	s.publishEvent(ctx, events.RouteAuthUserRegistered, map[string]any{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})

	return user, nil
}

// GetByID retrieves a user by their ID.
func (s *userService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		s.logger.Error("failed to get user", "user_id", id, "error", err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetByEmail retrieves a user by their email address.
func (s *userService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		s.logger.Error("failed to get user by email", "email", email, "error", err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetAll retrieves all users.
func (s *userService) GetAll(ctx context.Context) ([]*domain.User, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		s.logger.Error("failed to get all users", "error", err)
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	return users, nil
}

// Update modifies an existing user's information.
func (s *userService) Update(ctx context.Context, id int64, input domain.UpdateUserInput) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		s.logger.Error("failed to get user for update", "user_id", id, "error", err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if input.FirstName != nil {
		user.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		user.LastName = *input.LastName
	}
	if input.Active != nil {
		user.Active = *input.Active
	}

	if err := s.repo.Update(ctx, user); err != nil {
		s.logger.Error("failed to update user", "user_id", id, "error", err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.Info("user updated successfully", "user_id", id)

	// Publish user.updated event
	s.publishEvent(ctx, events.RouteAuthUserUpdated, map[string]any{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"active":     user.Active,
	})

	return user, nil
}

// Delete removes a user by their ID.
func (s *userService) Delete(ctx context.Context, id int64) error {
	// Get user before deletion to include in event
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUserNotFound
		}
		s.logger.Error("failed to get user for deletion", "user_id", id, "error", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("failed to delete user", "user_id", id, "error", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	s.logger.Info("user deleted successfully", "user_id", id)

	// Publish user.deleted event
	s.publishEvent(ctx, events.RouteAuthUserDeleted, map[string]any{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})

	return nil
}

// ResetPassword sets a new password for a user.
func (s *userService) ResetPassword(ctx context.Context, id int64, newPassword string) error {
	user := &domain.User{}
	if err := user.SetPassword(newPassword); err != nil {
		s.logger.Error("failed to hash new password", "error", err)
		return fmt.Errorf("failed to reset password: %w", err)
	}

	if err := s.repo.UpdatePassword(ctx, id, user.Password); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUserNotFound
		}
		s.logger.Error("failed to update password", "user_id", id, "error", err)
		return fmt.Errorf("failed to reset password: %w", err)
	}

	s.logger.Info("password reset successfully", "user_id", id)
	return nil
}

// publishEvent publishes an event if the publisher is available
func (s *userService) publishEvent(ctx context.Context, routingKey string, data map[string]any) {
	if s.publisher == nil {
		return
	}
	if err := s.publisher.PublishEvent(ctx, routingKey, "auth-service", data); err != nil {
		s.logger.Warn("failed to publish event", "routing_key", routingKey, "error", err)
	}
}
