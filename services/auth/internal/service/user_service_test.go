package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/repository"
	"github.com/naruneph/go-micro/services/auth/internal/service"
)

// mockUserRepository is a mock implementation of repository.UserRepository
type mockUserRepository struct {
	createFn         func(ctx context.Context, user *domain.User) error
	getByIDFn        func(ctx context.Context, id int64) (*domain.User, error)
	getByEmailFn     func(ctx context.Context, email string) (*domain.User, error)
	getAllFn         func(ctx context.Context) ([]*domain.User, error)
	updateFn         func(ctx context.Context, user *domain.User) error
	deleteFn         func(ctx context.Context, id int64) error
	updatePasswordFn func(ctx context.Context, id int64, hashedPassword string) error
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User) error {
	if m.createFn != nil {
		return m.createFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, repository.ErrNotFound
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}
	return nil, repository.ErrNotFound
}

func (m *mockUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	if m.getAllFn != nil {
		return m.getAllFn(ctx)
	}
	return nil, nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *domain.User) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func (m *mockUserRepository) UpdatePassword(ctx context.Context, id int64, hashedPassword string) error {
	if m.updatePasswordFn != nil {
		return m.updatePasswordFn(ctx, id, hashedPassword)
	}
	return nil
}

func newTestLogger() *logger.Logger {
	return logger.New(logger.Config{Level: "error", Format: "json"})
}

func createTestUser(password string) *domain.User {
	user := &domain.User{
		ID:        1,
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Active:    true,
	}
	_ = user.SetPassword(password)
	return user
}

func TestUserService_Authenticate_Success(t *testing.T) {
	password := "correctpassword"
	user := createTestUser(password)

	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			if email == user.Email {
				return user, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	resp, err := svc.Authenticate(context.Background(), domain.AuthenticateInput{
		Email:    user.Email,
		Password: password,
	})

	if err != nil {
		t.Errorf("Authenticate() error = %v, want nil", err)
	}
	if resp == nil {
		t.Fatal("Authenticate() response is nil")
	}
	if resp.User.ID != user.ID {
		t.Errorf("Authenticate() user ID = %d, want %d", resp.User.ID, user.ID)
	}
}

func TestUserService_Authenticate_UserNotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	resp, err := svc.Authenticate(context.Background(), domain.AuthenticateInput{
		Email:    "nonexistent@example.com",
		Password: "anypassword",
	})

	if err == nil {
		t.Error("Authenticate() error = nil, want error")
	}
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("Authenticate() error = %v, want ErrInvalidCredentials", err)
	}
	if resp != nil {
		t.Errorf("Authenticate() response = %v, want nil", resp)
	}
}

func TestUserService_Authenticate_InvalidPassword(t *testing.T) {
	user := createTestUser("correctpassword")

	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return user, nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	resp, err := svc.Authenticate(context.Background(), domain.AuthenticateInput{
		Email:    user.Email,
		Password: "wrongpassword",
	})

	if err == nil {
		t.Error("Authenticate() error = nil, want error")
	}
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("Authenticate() error = %v, want ErrInvalidCredentials", err)
	}
	if resp != nil {
		t.Errorf("Authenticate() response = %v, want nil", resp)
	}
}

func TestUserService_Authenticate_InactiveUser(t *testing.T) {
	user := createTestUser("password123")
	user.Active = false

	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return user, nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	resp, err := svc.Authenticate(context.Background(), domain.AuthenticateInput{
		Email:    user.Email,
		Password: "password123",
	})

	if err == nil {
		t.Error("Authenticate() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserInactive) {
		t.Errorf("Authenticate() error = %v, want ErrUserInactive", err)
	}
	if resp != nil {
		t.Errorf("Authenticate() response = %v, want nil", resp)
	}
}

func TestUserService_Authenticate_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, errors.New("database connection error")
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	resp, err := svc.Authenticate(context.Background(), domain.AuthenticateInput{
		Email:    "test@example.com",
		Password: "password",
	})

	if err == nil {
		t.Error("Authenticate() error = nil, want error")
	}
	if resp != nil {
		t.Errorf("Authenticate() response = %v, want nil", resp)
	}
}

func TestUserService_Create_Success(t *testing.T) {
	var createdUser *domain.User
	repo := &mockUserRepository{
		createFn: func(ctx context.Context, user *domain.User) error {
			user.ID = 1
			createdUser = user
			return nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	input := domain.CreateUserInput{
		Email:     "new@example.com",
		FirstName: "Jane",
		LastName:  "Doe",
		Password:  "securepassword",
	}

	user, err := svc.Create(context.Background(), input)

	if err != nil {
		t.Errorf("Create() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("Create() user is nil")
	}
	if user.Email != input.Email {
		t.Errorf("Create() email = %q, want %q", user.Email, input.Email)
	}
	if user.FirstName != input.FirstName {
		t.Errorf("Create() firstName = %q, want %q", user.FirstName, input.FirstName)
	}
	if !user.Active {
		t.Error("Create() user should be active by default")
	}
	if createdUser.Password == input.Password {
		t.Error("Create() should hash the password")
	}
}

func TestUserService_Create_DuplicateEmail(t *testing.T) {
	repo := &mockUserRepository{
		createFn: func(ctx context.Context, user *domain.User) error {
			return repository.ErrDuplicateEmail
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	input := domain.CreateUserInput{
		Email:     "existing@example.com",
		FirstName: "Jane",
		LastName:  "Doe",
		Password:  "password123",
	}

	user, err := svc.Create(context.Background(), input)

	if err == nil {
		t.Error("Create() error = nil, want error")
	}
	if !errors.Is(err, service.ErrEmailExists) {
		t.Errorf("Create() error = %v, want ErrEmailExists", err)
	}
	if user != nil {
		t.Errorf("Create() user = %v, want nil", user)
	}
}

func TestUserService_Create_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		createFn: func(ctx context.Context, user *domain.User) error {
			return errors.New("database error")
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	input := domain.CreateUserInput{
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Password:  "password123",
	}

	user, err := svc.Create(context.Background(), input)

	if err == nil {
		t.Error("Create() error = nil, want error")
	}
	if user != nil {
		t.Errorf("Create() user = %v, want nil", user)
	}
}

func TestUserService_GetByID_Success(t *testing.T) {
	expectedUser := createTestUser("password")

	repo := &mockUserRepository{
		getByIDFn: func(ctx context.Context, id int64) (*domain.User, error) {
			if id == expectedUser.ID {
				return expectedUser, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	user, err := svc.GetByID(context.Background(), expectedUser.ID)

	if err != nil {
		t.Errorf("GetByID() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("GetByID() user is nil")
	}
	if user.ID != expectedUser.ID {
		t.Errorf("GetByID() id = %d, want %d", user.ID, expectedUser.ID)
	}
}

func TestUserService_GetByID_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByIDFn: func(ctx context.Context, id int64) (*domain.User, error) {
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	user, err := svc.GetByID(context.Background(), 999)

	if err == nil {
		t.Error("GetByID() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Errorf("GetByID() error = %v, want ErrUserNotFound", err)
	}
	if user != nil {
		t.Errorf("GetByID() user = %v, want nil", user)
	}
}

func TestUserService_GetByEmail_Success(t *testing.T) {
	expectedUser := createTestUser("password")

	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			if email == expectedUser.Email {
				return expectedUser, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	user, err := svc.GetByEmail(context.Background(), expectedUser.Email)

	if err != nil {
		t.Errorf("GetByEmail() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("GetByEmail() user is nil")
	}
	if user.Email != expectedUser.Email {
		t.Errorf("GetByEmail() email = %q, want %q", user.Email, expectedUser.Email)
	}
}

func TestUserService_GetByEmail_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	user, err := svc.GetByEmail(context.Background(), "nonexistent@example.com")

	if err == nil {
		t.Error("GetByEmail() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Errorf("GetByEmail() error = %v, want ErrUserNotFound", err)
	}
	if user != nil {
		t.Errorf("GetByEmail() user = %v, want nil", user)
	}
}

func TestUserService_GetAll_Success(t *testing.T) {
	expectedUsers := []*domain.User{
		{ID: 1, Email: "user1@example.com"},
		{ID: 2, Email: "user2@example.com"},
	}

	repo := &mockUserRepository{
		getAllFn: func(ctx context.Context) ([]*domain.User, error) {
			return expectedUsers, nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	users, err := svc.GetAll(context.Background())

	if err != nil {
		t.Errorf("GetAll() error = %v, want nil", err)
	}
	if len(users) != len(expectedUsers) {
		t.Errorf("GetAll() count = %d, want %d", len(users), len(expectedUsers))
	}
}

func TestUserService_GetAll_Empty(t *testing.T) {
	repo := &mockUserRepository{
		getAllFn: func(ctx context.Context) ([]*domain.User, error) {
			return []*domain.User{}, nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	users, err := svc.GetAll(context.Background())

	if err != nil {
		t.Errorf("GetAll() error = %v, want nil", err)
	}
	if len(users) != 0 {
		t.Errorf("GetAll() count = %d, want 0", len(users))
	}
}

func TestUserService_GetAll_Error(t *testing.T) {
	repo := &mockUserRepository{
		getAllFn: func(ctx context.Context) ([]*domain.User, error) {
			return nil, errors.New("database error")
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	users, err := svc.GetAll(context.Background())

	if err == nil {
		t.Error("GetAll() error = nil, want error")
	}
	if users != nil {
		t.Errorf("GetAll() users = %v, want nil", users)
	}
}

func TestUserService_Update_Success(t *testing.T) {
	existingUser := createTestUser("password")

	repo := &mockUserRepository{
		getByIDFn: func(ctx context.Context, id int64) (*domain.User, error) {
			if id == existingUser.ID {
				return existingUser, nil
			}
			return nil, repository.ErrNotFound
		},
		updateFn: func(ctx context.Context, user *domain.User) error {
			return nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)

	newFirstName := "Jane"
	newLastName := "Smith"
	active := false

	input := domain.UpdateUserInput{
		FirstName: &newFirstName,
		LastName:  &newLastName,
		Active:    &active,
	}

	user, err := svc.Update(context.Background(), existingUser.ID, input)

	if err != nil {
		t.Errorf("Update() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("Update() user is nil")
	}
	if user.FirstName != newFirstName {
		t.Errorf("Update() firstName = %q, want %q", user.FirstName, newFirstName)
	}
	if user.LastName != newLastName {
		t.Errorf("Update() lastName = %q, want %q", user.LastName, newLastName)
	}
	if user.Active != active {
		t.Errorf("Update() active = %v, want %v", user.Active, active)
	}
}

func TestUserService_Update_PartialUpdate(t *testing.T) {
	existingUser := createTestUser("password")
	originalLastName := existingUser.LastName

	repo := &mockUserRepository{
		getByIDFn: func(ctx context.Context, id int64) (*domain.User, error) {
			return existingUser, nil
		},
		updateFn: func(ctx context.Context, user *domain.User) error {
			return nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)

	newFirstName := "UpdatedFirstName"
	input := domain.UpdateUserInput{
		FirstName: &newFirstName,
	}

	user, err := svc.Update(context.Background(), existingUser.ID, input)

	if err != nil {
		t.Errorf("Update() error = %v, want nil", err)
	}
	if user.FirstName != newFirstName {
		t.Errorf("Update() firstName = %q, want %q", user.FirstName, newFirstName)
	}
	if user.LastName != originalLastName {
		t.Errorf("Update() lastName changed from %q to %q", originalLastName, user.LastName)
	}
}

func TestUserService_Update_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		getByIDFn: func(ctx context.Context, id int64) (*domain.User, error) {
			return nil, repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)

	firstName := "Test"
	input := domain.UpdateUserInput{FirstName: &firstName}

	user, err := svc.Update(context.Background(), 999, input)

	if err == nil {
		t.Error("Update() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Errorf("Update() error = %v, want ErrUserNotFound", err)
	}
	if user != nil {
		t.Errorf("Update() user = %v, want nil", user)
	}
}

func TestUserService_Delete_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		deleteFn: func(ctx context.Context, id int64) error {
			return repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	err := svc.Delete(context.Background(), 999)

	if err == nil {
		t.Error("Delete() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Errorf("Delete() error = %v, want ErrUserNotFound", err)
	}
}

func TestUserService_Delete_Error(t *testing.T) {
	repo := &mockUserRepository{
		deleteFn: func(ctx context.Context, id int64) error {
			return errors.New("database error")
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	err := svc.Delete(context.Background(), 1)

	if err == nil {
		t.Error("Delete() error = nil, want error")
	}
}

func TestUserService_ResetPassword_Success(t *testing.T) {
	var updatedPassword string
	repo := &mockUserRepository{
		updatePasswordFn: func(ctx context.Context, id int64, hashedPassword string) error {
			updatedPassword = hashedPassword
			return nil
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	err := svc.ResetPassword(context.Background(), 1, "newpassword123")

	if err != nil {
		t.Errorf("ResetPassword() error = %v, want nil", err)
	}
	if updatedPassword == "" {
		t.Error("ResetPassword() did not update password")
	}
	if updatedPassword == "newpassword123" {
		t.Error("ResetPassword() should hash the password")
	}
}

func TestUserService_ResetPassword_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		updatePasswordFn: func(ctx context.Context, id int64, hashedPassword string) error {
			return repository.ErrNotFound
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	err := svc.ResetPassword(context.Background(), 999, "newpassword")

	if err == nil {
		t.Error("ResetPassword() error = nil, want error")
	}
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Errorf("ResetPassword() error = %v, want ErrUserNotFound", err)
	}
}

func TestUserService_ResetPassword_Error(t *testing.T) {
	repo := &mockUserRepository{
		updatePasswordFn: func(ctx context.Context, id int64, hashedPassword string) error {
			return errors.New("database error")
		},
	}

	svc := service.NewUserService(repo, newTestLogger(), nil)
	err := svc.ResetPassword(context.Background(), 1, "newpassword")

	if err == nil {
		t.Error("ResetPassword() error = nil, want error")
	}
}
