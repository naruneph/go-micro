package errors_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	apperrors "github.com/naruneph/go-micro/pkg/errors"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		appErr   *apperrors.AppError
		expected string
	}{
		{
			name:     "error without wrapped error",
			appErr:   apperrors.New("NOT_FOUND", "user not found", http.StatusNotFound),
			expected: "user not found",
		},
		{
			name:     "error with wrapped error via NotFound",
			appErr:   apperrors.NotFound("user"),
			expected: "user not found: resource not found",
		},
		{
			name:     "error with wrapped error via Internal",
			appErr:   apperrors.Internal(apperrors.ErrInternal, "something went wrong"),
			expected: "something went wrong: internal server error",
		},
		{
			name:     "bad request error includes wrapped sentinel",
			appErr:   apperrors.BadRequest("invalid email format"),
			expected: "invalid email format: bad request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.appErr.Error(); got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	originalErr := errors.New("original error")
	appErr := apperrors.Wrap(originalErr, "WRAPPED", "wrapped error", http.StatusInternalServerError)

	unwrapped := appErr.Unwrap()
	if !errors.Is(unwrapped, originalErr) {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, originalErr)
	}
}

func TestAppError_HTTPStatus(t *testing.T) {
	appErr := apperrors.NotFound("resource")
	if got := appErr.HTTPStatus(); got != http.StatusNotFound {
		t.Errorf("HTTPStatus() = %d, want %d", got, http.StatusNotFound)
	}
}

func TestNew(t *testing.T) {
	appErr := apperrors.New("CUSTOM_CODE", "custom message", http.StatusTeapot)

	if appErr.Code != "CUSTOM_CODE" {
		t.Errorf("Code = %q, want %q", appErr.Code, "CUSTOM_CODE")
	}
	if appErr.Message != "custom message" {
		t.Errorf("Message = %q, want %q", appErr.Message, "custom message")
	}
	if appErr.Status != http.StatusTeapot {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusTeapot)
	}
}

func TestWrap(t *testing.T) {
	originalErr := errors.New("database connection failed")
	appErr := apperrors.Wrap(originalErr, "DB_ERROR", "failed to fetch user", http.StatusInternalServerError)

	if !errors.Is(appErr, originalErr) {
		t.Error("wrapped error should be detectable with errors.Is")
	}
}

func TestNotFound(t *testing.T) {
	appErr := apperrors.NotFound("user")

	if appErr.Status != http.StatusNotFound {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusNotFound)
	}
	if appErr.Code != "NOT_FOUND" {
		t.Errorf("Code = %q, want %q", appErr.Code, "NOT_FOUND")
	}
	if appErr.Message != "user not found" {
		t.Errorf("Message = %q, want %q", appErr.Message, "user not found")
	}
	if !errors.Is(appErr, apperrors.ErrNotFound) {
		t.Error("should wrap ErrNotFound sentinel")
	}
}

func TestBadRequest(t *testing.T) {
	appErr := apperrors.BadRequest("invalid input")

	if appErr.Status != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusBadRequest)
	}
	if appErr.Code != "BAD_REQUEST" {
		t.Errorf("Code = %q, want %q", appErr.Code, "BAD_REQUEST")
	}
	if !errors.Is(appErr, apperrors.ErrBadRequest) {
		t.Error("should wrap ErrBadRequest sentinel")
	}
}

func TestInvalidInput(t *testing.T) {
	appErr := apperrors.InvalidInput("email is required")

	if appErr.Status != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusBadRequest)
	}
	if appErr.Code != "INVALID_INPUT" {
		t.Errorf("Code = %q, want %q", appErr.Code, "INVALID_INPUT")
	}
	if !errors.Is(appErr, apperrors.ErrInvalidInput) {
		t.Error("should wrap ErrInvalidInput sentinel")
	}
}

func TestUnauthorized(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		appErr := apperrors.Unauthorized("token expired")
		if appErr.Message != "token expired" {
			t.Errorf("Message = %q, want %q", appErr.Message, "token expired")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		appErr := apperrors.Unauthorized("")
		if appErr.Message != "unauthorized access" {
			t.Errorf("Message = %q, want %q", appErr.Message, "unauthorized access")
		}
	})

	t.Run("has correct status", func(t *testing.T) {
		appErr := apperrors.Unauthorized("test")
		if appErr.Status != http.StatusUnauthorized {
			t.Errorf("Status = %d, want %d", appErr.Status, http.StatusUnauthorized)
		}
	})
}

func TestForbidden(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		appErr := apperrors.Forbidden("admin access required")
		if appErr.Message != "admin access required" {
			t.Errorf("Message = %q, want %q", appErr.Message, "admin access required")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		appErr := apperrors.Forbidden("")
		if appErr.Message != "access forbidden" {
			t.Errorf("Message = %q, want %q", appErr.Message, "access forbidden")
		}
	})

	t.Run("has correct status", func(t *testing.T) {
		appErr := apperrors.Forbidden("test")
		if appErr.Status != http.StatusForbidden {
			t.Errorf("Status = %d, want %d", appErr.Status, http.StatusForbidden)
		}
	})
}

func TestConflict(t *testing.T) {
	appErr := apperrors.Conflict("email")

	if appErr.Status != http.StatusConflict {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusConflict)
	}
	if appErr.Message != "email already exists" {
		t.Errorf("Message = %q, want %q", appErr.Message, "email already exists")
	}
	if !errors.Is(appErr, apperrors.ErrConflict) {
		t.Error("should wrap ErrConflict sentinel")
	}
}

func TestInternal(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		originalErr := errors.New("db error")
		appErr := apperrors.Internal(originalErr, "database operation failed")

		if appErr.Message != "database operation failed" {
			t.Errorf("Message = %q, want %q", appErr.Message, "database operation failed")
		}
		if !errors.Is(appErr, originalErr) {
			t.Error("should wrap original error")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		appErr := apperrors.Internal(nil, "")
		if appErr.Message != "internal server error" {
			t.Errorf("Message = %q, want %q", appErr.Message, "internal server error")
		}
	})

	t.Run("has correct status", func(t *testing.T) {
		appErr := apperrors.Internal(nil, "test")
		if appErr.Status != http.StatusInternalServerError {
			t.Errorf("Status = %d, want %d", appErr.Status, http.StatusInternalServerError)
		}
	})
}

func TestAuthenticationFailed(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		appErr := apperrors.AuthenticationFailed("wrong password")
		if appErr.Message != "wrong password" {
			t.Errorf("Message = %q, want %q", appErr.Message, "wrong password")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		appErr := apperrors.AuthenticationFailed("")
		if appErr.Message != "invalid credentials" {
			t.Errorf("Message = %q, want %q", appErr.Message, "invalid credentials")
		}
	})

	t.Run("wraps ErrAuthentication", func(t *testing.T) {
		appErr := apperrors.AuthenticationFailed("test")
		if !errors.Is(appErr, apperrors.ErrAuthentication) {
			t.Error("should wrap ErrAuthentication sentinel")
		}
	})
}

func TestServiceUnavailable(t *testing.T) {
	appErr := apperrors.ServiceUnavailable("auth")

	if appErr.Status != http.StatusServiceUnavailable {
		t.Errorf("Status = %d, want %d", appErr.Status, http.StatusServiceUnavailable)
	}
	if appErr.Message != "auth service is unavailable" {
		t.Errorf("Message = %q, want %q", appErr.Message, "auth service is unavailable")
	}
	if appErr.Code != "SERVICE_UNAVAILABLE" {
		t.Errorf("Code = %q, want %q", appErr.Code, "SERVICE_UNAVAILABLE")
	}
}

func TestIsAppError(t *testing.T) {
	t.Run("returns true for AppError", func(t *testing.T) {
		appErr := apperrors.NotFound("test")
		if !apperrors.IsAppError(appErr) {
			t.Error("IsAppError() should return true for AppError")
		}
	})

	t.Run("returns true for wrapped AppError", func(t *testing.T) {
		appErr := apperrors.NotFound("test")
		wrapped := fmt.Errorf("wrapped: %w", appErr)
		if !apperrors.IsAppError(wrapped) {
			t.Error("IsAppError() should return true for wrapped AppError")
		}
	})

	t.Run("returns false for standard error", func(t *testing.T) {
		stdErr := errors.New("standard error")
		if apperrors.IsAppError(stdErr) {
			t.Error("IsAppError() should return false for standard error")
		}
	})

	t.Run("returns false for nil", func(t *testing.T) {
		if apperrors.IsAppError(nil) {
			t.Error("IsAppError() should return false for nil")
		}
	})
}

func TestAsAppError(t *testing.T) {
	t.Run("extracts AppError", func(t *testing.T) {
		appErr := apperrors.NotFound("user")
		result, ok := apperrors.AsAppError(appErr)

		if !ok {
			t.Error("AsAppError() should return true for AppError")
		}
		if result.Code != "NOT_FOUND" {
			t.Errorf("Code = %q, want %q", result.Code, "NOT_FOUND")
		}
	})

	t.Run("extracts wrapped AppError", func(t *testing.T) {
		appErr := apperrors.BadRequest("invalid")
		wrapped := fmt.Errorf("context: %w", appErr)
		result, ok := apperrors.AsAppError(wrapped)

		if !ok {
			t.Error("AsAppError() should return true for wrapped AppError")
		}
		if result.Code != "BAD_REQUEST" {
			t.Errorf("Code = %q, want %q", result.Code, "BAD_REQUEST")
		}
	})

	t.Run("returns false for standard error", func(t *testing.T) {
		stdErr := errors.New("standard error")
		_, ok := apperrors.AsAppError(stdErr)
		if ok {
			t.Error("AsAppError() should return false for standard error")
		}
	})
}

func TestStatusCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{
			name:     "AppError returns its status",
			err:      apperrors.NotFound("test"),
			expected: http.StatusNotFound,
		},
		{
			name:     "wrapped AppError returns its status",
			err:      fmt.Errorf("wrap: %w", apperrors.BadRequest("test")),
			expected: http.StatusBadRequest,
		},
		{
			name:     "ErrNotFound sentinel",
			err:      apperrors.ErrNotFound,
			expected: http.StatusNotFound,
		},
		{
			name:     "ErrUnauthorized sentinel",
			err:      apperrors.ErrUnauthorized,
			expected: http.StatusUnauthorized,
		},
		{
			name:     "ErrAuthentication sentinel",
			err:      apperrors.ErrAuthentication,
			expected: http.StatusUnauthorized,
		},
		{
			name:     "ErrForbidden sentinel",
			err:      apperrors.ErrForbidden,
			expected: http.StatusForbidden,
		},
		{
			name:     "ErrBadRequest sentinel",
			err:      apperrors.ErrBadRequest,
			expected: http.StatusBadRequest,
		},
		{
			name:     "ErrInvalidInput sentinel",
			err:      apperrors.ErrInvalidInput,
			expected: http.StatusBadRequest,
		},
		{
			name:     "ErrConflict sentinel",
			err:      apperrors.ErrConflict,
			expected: http.StatusConflict,
		},
		{
			name:     "unknown error returns 500",
			err:      errors.New("unknown error"),
			expected: http.StatusInternalServerError,
		},
		{
			name:     "wrapped sentinel error",
			err:      fmt.Errorf("wrap: %w", apperrors.ErrNotFound),
			expected: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := apperrors.StatusCode(tt.err); got != tt.expected {
				t.Errorf("StatusCode() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestIs(t *testing.T) {
	originalErr := errors.New("original")
	wrappedErr := fmt.Errorf("wrapped: %w", originalErr)

	if !apperrors.Is(wrappedErr, originalErr) {
		t.Error("Is() should detect wrapped error")
	}

	if apperrors.Is(wrappedErr, errors.New("other")) {
		t.Error("Is() should return false for different error")
	}
}

func TestAs(t *testing.T) {
	appErr := apperrors.NotFound("test")
	wrappedErr := fmt.Errorf("wrapped: %w", appErr)

	var target *apperrors.AppError
	if !apperrors.As(wrappedErr, &target) {
		t.Error("As() should extract AppError from wrapped error")
	}

	if target.Code != "NOT_FOUND" {
		t.Errorf("Code = %q, want %q", target.Code, "NOT_FOUND")
	}
}

func TestErrorChaining(t *testing.T) {
	// Test that errors can be properly chained and unwrapped
	dbErr := errors.New("connection refused")
	repoErr := fmt.Errorf("repository error: %w", dbErr)
	appErr := apperrors.Internal(repoErr, "failed to fetch user")

	// Should be able to detect the original error
	if !errors.Is(appErr, dbErr) {
		t.Error("should be able to detect original error through chain")
	}

	// Should be able to detect intermediate error
	if !errors.Is(appErr, repoErr) {
		t.Error("should be able to detect intermediate error through chain")
	}
}
