package httputil_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/naruneph/go-micro/pkg/errors"
	"github.com/naruneph/go-micro/pkg/httputil"
)

// ==================== Response Tests ====================

func TestJSON(t *testing.T) {
	t.Run("sends JSON with correct content type", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := map[string]string{"key": "value"}

		httputil.JSON(w, http.StatusOK, data)

		if ct := w.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want %q", ct, "application/json")
		}
	})

	t.Run("sends correct status code", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.JSON(w, http.StatusCreated, nil)

		if w.Code != http.StatusCreated {
			t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
		}
	})

	t.Run("encodes data as JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := map[string]string{"name": "John"}

		httputil.JSON(w, http.StatusOK, data)

		var result map[string]string
		if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if result["name"] != "John" {
			t.Errorf("name = %q, want %q", result["name"], "John")
		}
	})

	t.Run("handles nil data", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.JSON(w, http.StatusNoContent, nil)

		if w.Body.Len() != 0 {
			t.Errorf("body should be empty for nil data, got %d bytes", w.Body.Len())
		}
	})
}

func TestSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]int{"id": 123}

	httputil.Success(w, http.StatusOK, "operation successful", data)

	var resp httputil.Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Error("Success should be true")
	}
	if resp.Message != "operation successful" {
		t.Errorf("Message = %q, want %q", resp.Message, "operation successful")
	}
}

func TestOK(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"status": "healthy"}

	httputil.OK(w, data)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp httputil.Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Error("Success should be true")
	}
}

func TestCreated(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]int{"id": 1}

	httputil.Created(w, data)

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
	}

	var resp httputil.Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Error("Success should be true")
	}
}

func TestNoContent(t *testing.T) {
	w := httptest.NewRecorder()

	httputil.NoContent(w)

	if w.Code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNoContent)
	}
	if w.Body.Len() != 0 {
		t.Errorf("body should be empty, got %d bytes", w.Body.Len())
	}
}

func TestError(t *testing.T) {
	t.Run("handles AppError", func(t *testing.T) {
		w := httptest.NewRecorder()
		appErr := errors.NotFound("user")

		httputil.Error(w, appErr)

		if w.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
		}

		var resp httputil.ErrorResponse
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if resp.Success {
			t.Error("Success should be false")
		}
		if resp.Code != "NOT_FOUND" {
			t.Errorf("Code = %q, want %q", resp.Code, "NOT_FOUND")
		}
	})

	t.Run("handles standard error", func(t *testing.T) {
		w := httptest.NewRecorder()
		stdErr := errors.ErrNotFound

		httputil.Error(w, stdErr)

		if w.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
		}
	})

	t.Run("handles nil error", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Error(w, nil)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", w.Code, http.StatusInternalServerError)
		}
	})
}

func TestBadRequest(t *testing.T) {
	w := httptest.NewRecorder()

	httputil.BadRequest(w, "invalid input")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var resp httputil.ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Error != "invalid input" {
		t.Errorf("Error = %q, want %q", resp.Error, "invalid input")
	}
	if resp.Code != "BAD_REQUEST" {
		t.Errorf("Code = %q, want %q", resp.Code, "BAD_REQUEST")
	}
}

func TestUnauthorized(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Unauthorized(w, "token expired")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "token expired" {
			t.Errorf("Error = %q, want %q", resp.Error, "token expired")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Unauthorized(w, "")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "unauthorized" {
			t.Errorf("Error = %q, want %q", resp.Error, "unauthorized")
		}
	})

	t.Run("returns 401 status", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Unauthorized(w, "test")

		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})
}

func TestForbidden(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Forbidden(w, "admin only")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "admin only" {
			t.Errorf("Error = %q, want %q", resp.Error, "admin only")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.Forbidden(w, "")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "forbidden" {
			t.Errorf("Error = %q, want %q", resp.Error, "forbidden")
		}
	})
}

func TestNotFound(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.NotFound(w, "user not found")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "user not found" {
			t.Errorf("Error = %q, want %q", resp.Error, "user not found")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.NotFound(w, "")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "resource not found" {
			t.Errorf("Error = %q, want %q", resp.Error, "resource not found")
		}
	})
}

func TestInternalError(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.InternalError(w, "database error")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "database error" {
			t.Errorf("Error = %q, want %q", resp.Error, "database error")
		}
	})

	t.Run("with empty message uses default", func(t *testing.T) {
		w := httptest.NewRecorder()

		httputil.InternalError(w, "")

		var resp httputil.ErrorResponse
		json.NewDecoder(w.Body).Decode(&resp)

		if resp.Error != "internal server error" {
			t.Errorf("Error = %q, want %q", resp.Error, "internal server error")
		}
	})
}

// ==================== Request Tests ====================

func TestDecodeJSON(t *testing.T) {
	type testPayload struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	t.Run("decodes valid JSON", func(t *testing.T) {
		body := `{"name": "John", "email": "john@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if payload.Name != "John" {
			t.Errorf("Name = %q, want %q", payload.Name, "John")
		}
		if payload.Email != "john@example.com" {
			t.Errorf("Email = %q, want %q", payload.Email, "john@example.com")
		}
	})

	t.Run("returns error for nil body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Body = nil

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for nil body")
		}
	})

	t.Run("returns error for empty body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for empty body")
		}
		if !strings.Contains(err.Error(), "empty") {
			t.Errorf("error should mention 'empty', got: %v", err)
		}
	})

	t.Run("returns error for invalid JSON syntax", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{invalid json}`))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for invalid JSON")
		}
	})

	t.Run("returns error for unknown fields", func(t *testing.T) {
		body := `{"name": "John", "unknown_field": "value"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for unknown field")
		}
	})

	t.Run("returns error for multiple JSON objects", func(t *testing.T) {
		body := `{"name": "John"}{"name": "Jane"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for multiple JSON objects")
		}
		if !strings.Contains(err.Error(), "single") {
			t.Errorf("error should mention 'single', got: %v", err)
		}
	})

	t.Run("returns error for body too large", func(t *testing.T) {
		// Create a body larger than MaxBodySize (1MB)
		largeBody := strings.Repeat("a", httputil.MaxBodySize+1)
		body := `{"name": "` + largeBody + `"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for body too large")
		}
	})

	t.Run("returns error for wrong type", func(t *testing.T) {
		body := `{"name": 123}` // name should be string, not number
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSON(req, &payload)

		if err == nil {
			t.Fatal("expected error for wrong type")
		}
	})
}

func TestDecodeJSONStrict(t *testing.T) {
	type testPayload struct {
		Email string `json:"email"`
	}

	t.Run("decodes and validates successfully", func(t *testing.T) {
		body := `{"email": "test@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		validator := func(v any) error {
			return nil // valid
		}

		var payload testPayload
		err := httputil.DecodeJSONStrict(req, &payload, validator)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("returns decode error before validation", func(t *testing.T) {
		body := `{invalid}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		validatorCalled := false
		validator := func(v any) error {
			validatorCalled = true
			return nil
		}

		var payload testPayload
		err := httputil.DecodeJSONStrict(req, &payload, validator)

		if err == nil {
			t.Fatal("expected decode error")
		}
		if validatorCalled {
			t.Error("validator should not be called if decode fails")
		}
	})

	t.Run("returns validation error", func(t *testing.T) {
		body := `{"email": "invalid"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		validator := func(v any) error {
			return errors.ErrInvalidInput
		}

		var payload testPayload
		err := httputil.DecodeJSONStrict(req, &payload, validator)

		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("handles nil validator", func(t *testing.T) {
		body := `{"email": "test@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

		var payload testPayload
		err := httputil.DecodeJSONStrict(req, &payload, nil)

		if err != nil {
			t.Fatalf("unexpected error with nil validator: %v", err)
		}
	})
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		expected string
	}{
		{
			name:     "valid bearer token",
			header:   "Bearer abc123token",
			expected: "abc123token",
		},
		{
			name:     "empty header",
			header:   "",
			expected: "",
		},
		{
			name:     "missing Bearer prefix",
			header:   "abc123token",
			expected: "",
		},
		{
			name:     "wrong prefix",
			header:   "Basic abc123",
			expected: "",
		},
		{
			name:     "Bearer only",
			header:   "Bearer ",
			expected: "",
		},
		{
			name:     "lowercase bearer",
			header:   "bearer abc123",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			got := httputil.GetBearerToken(req)
			if got != tt.expected {
				t.Errorf("GetBearerToken() = %q, want %q", got, tt.expected)
			}
		})
	}
}

// ==================== Integration Tests ====================

func TestRequestResponseIntegration(t *testing.T) {
	type User struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	// Simulate a handler that decodes request and sends response
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user User
		if err := httputil.DecodeJSON(r, &user); err != nil {
			httputil.Error(w, err)
			return
		}

		if user.Email == "" {
			httputil.BadRequest(w, "email is required")
			return
		}

		httputil.Created(w, user)
	})

	t.Run("successful request/response", func(t *testing.T) {
		body := `{"name": "John", "email": "john@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		body := `{"name": "John", "email": ""}`
		req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		body := `{invalid}`
		req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})
}
