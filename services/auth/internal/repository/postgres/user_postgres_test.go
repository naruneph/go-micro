package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/naruneph/go-micro/services/auth/internal/domain"
	"github.com/naruneph/go-micro/services/auth/internal/repository"
	"github.com/naruneph/go-micro/services/auth/internal/repository/postgres"
)

func setupMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	return db, mock
}

func TestUserRepository_Create_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Password:  "hashedpassword",
		Active:    true,
	}

	rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO users`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Password, user.Active, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(rows)

	err := repo.Create(context.Background(), user)

	if err != nil {
		t.Errorf("Create() error = %v, want nil", err)
	}
	if user.ID != 1 {
		t.Errorf("Create() user.ID = %d, want 1", user.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		Email:     "existing@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Password:  "hashedpassword",
		Active:    true,
	}

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO users`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Password, user.Active, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("pq: duplicate key value violates unique constraint \"users_email_key\" (SQLSTATE 23505)"))

	err := repo.Create(context.Background(), user)

	if err == nil {
		t.Error("Create() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrDuplicateEmail) {
		t.Errorf("Create() error = %v, want ErrDuplicateEmail", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Create_DBError(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Password:  "hashedpassword",
		Active:    true,
	}

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO users`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Password, user.Active, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("database connection error"))

	err := repo.Create(context.Background(), user)

	if err == nil {
		t.Error("Create() error = nil, want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "email", "first_name", "last_name", "password", "active", "created_at", "updated_at"}).
		AddRow(1, "test@example.com", "John", "Doe", "hashedpassword", true, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnRows(rows)

	user, err := repo.GetByID(context.Background(), 1)

	if err != nil {
		t.Errorf("GetByID() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("GetByID() user is nil")
	}
	if user.ID != 1 {
		t.Errorf("GetByID() user.ID = %d, want 1", user.ID)
	}
	if user.Email != "test@example.com" {
		t.Errorf("GetByID() user.Email = %q, want %q", user.Email, "test@example.com")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users WHERE id = $1`)).
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	user, err := repo.GetByID(context.Background(), 999)

	if err == nil {
		t.Error("GetByID() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
	if user != nil {
		t.Errorf("GetByID() user = %v, want nil", user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByEmail_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "email", "first_name", "last_name", "password", "active", "created_at", "updated_at"}).
		AddRow(1, "test@example.com", "John", "Doe", "hashedpassword", true, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users WHERE email = $1`)).
		WithArgs("test@example.com").
		WillReturnRows(rows)

	user, err := repo.GetByEmail(context.Background(), "test@example.com")

	if err != nil {
		t.Errorf("GetByEmail() error = %v, want nil", err)
	}
	if user == nil {
		t.Fatal("GetByEmail() user is nil")
	}
	if user.Email != "test@example.com" {
		t.Errorf("GetByEmail() user.Email = %q, want %q", user.Email, "test@example.com")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users WHERE email = $1`)).
		WithArgs("nonexistent@example.com").
		WillReturnError(sql.ErrNoRows)

	user, err := repo.GetByEmail(context.Background(), "nonexistent@example.com")

	if err == nil {
		t.Error("GetByEmail() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("GetByEmail() error = %v, want ErrNotFound", err)
	}
	if user != nil {
		t.Errorf("GetByEmail() user = %v, want nil", user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetAll_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "email", "first_name", "last_name", "password", "active", "created_at", "updated_at"}).
		AddRow(1, "user1@example.com", "John", "Doe", "hash1", true, now, now).
		AddRow(2, "user2@example.com", "Jane", "Smith", "hash2", true, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users ORDER BY last_name, first_name`)).
		WillReturnRows(rows)

	users, err := repo.GetAll(context.Background())

	if err != nil {
		t.Errorf("GetAll() error = %v, want nil", err)
	}
	if len(users) != 2 {
		t.Errorf("GetAll() count = %d, want 2", len(users))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetAll_Empty(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "email", "first_name", "last_name", "password", "active", "created_at", "updated_at"})

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users ORDER BY last_name, first_name`)).
		WillReturnRows(rows)

	users, err := repo.GetAll(context.Background())

	if err != nil {
		t.Errorf("GetAll() error = %v, want nil", err)
	}
	// nil slice is valid for no results in Go
	if len(users) != 0 {
		t.Errorf("GetAll() count = %d, want 0", len(users))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetAll_DBError(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, email, first_name, last_name, password, active, created_at, updated_at FROM users ORDER BY last_name, first_name`)).
		WillReturnError(errors.New("database error"))

	users, err := repo.GetAll(context.Background())

	if err == nil {
		t.Error("GetAll() error = nil, want error")
	}
	if users != nil {
		t.Errorf("GetAll() users = %v, want nil", users)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Update_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		ID:        1,
		Email:     "updated@example.com",
		FirstName: "Jane",
		LastName:  "Smith",
		Active:    true,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET email = $1, first_name = $2, last_name = $3, active = $4, updated_at = $5 WHERE id = $6`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Active, sqlmock.AnyArg(), user.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Update(context.Background(), user)

	if err != nil {
		t.Errorf("Update() error = %v, want nil", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Update_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		ID:        999,
		Email:     "updated@example.com",
		FirstName: "Jane",
		LastName:  "Smith",
		Active:    true,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET email = $1, first_name = $2, last_name = $3, active = $4, updated_at = $5 WHERE id = $6`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Active, sqlmock.AnyArg(), user.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.Update(context.Background(), user)

	if err == nil {
		t.Error("Update() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Update_DuplicateEmail(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	user := &domain.User{
		ID:        1,
		Email:     "existing@example.com",
		FirstName: "Jane",
		LastName:  "Smith",
		Active:    true,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET email = $1, first_name = $2, last_name = $3, active = $4, updated_at = $5 WHERE id = $6`)).
		WithArgs(user.Email, user.FirstName, user.LastName, user.Active, sqlmock.AnyArg(), user.ID).
		WillReturnError(errors.New("unique constraint violation 23505"))

	err := repo.Update(context.Background(), user)

	if err == nil {
		t.Error("Update() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrDuplicateEmail) {
		t.Errorf("Update() error = %v, want ErrDuplicateEmail", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Delete_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM users WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Delete(context.Background(), 1)

	if err != nil {
		t.Errorf("Delete() error = %v, want nil", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Delete_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM users WHERE id = $1`)).
		WithArgs(int64(999)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.Delete(context.Background(), 999)

	if err == nil {
		t.Error("Delete() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Delete_DBError(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM users WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnError(errors.New("database error"))

	err := repo.Delete(context.Background(), 1)

	if err == nil {
		t.Error("Delete() error = nil, want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_UpdatePassword_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET password = $1, updated_at = $2 WHERE id = $3`)).
		WithArgs("newhashedpassword", sqlmock.AnyArg(), int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.UpdatePassword(context.Background(), 1, "newhashedpassword")

	if err != nil {
		t.Errorf("UpdatePassword() error = %v, want nil", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_UpdatePassword_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET password = $1, updated_at = $2 WHERE id = $3`)).
		WithArgs("newhashedpassword", sqlmock.AnyArg(), int64(999)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.UpdatePassword(context.Background(), 999, "newhashedpassword")

	if err == nil {
		t.Error("UpdatePassword() error = nil, want error")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("UpdatePassword() error = %v, want ErrNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_UpdatePassword_DBError(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := postgres.NewUserRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE users SET password = $1, updated_at = $2 WHERE id = $3`)).
		WithArgs("newhashedpassword", sqlmock.AnyArg(), int64(1)).
		WillReturnError(errors.New("database error"))

	err := repo.UpdatePassword(context.Background(), 1, "newhashedpassword")

	if err == nil {
		t.Error("UpdatePassword() error = nil, want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
