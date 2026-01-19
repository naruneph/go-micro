package validator_test

import (
	"strings"
	"testing"

	"github.com/naruneph/go-micro/pkg/validator"
)

type testUser struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required,min=2,max=50"`
	Age      int    `json:"age" validate:"gte=0,lte=150"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role" validate:"oneof=admin user guest"`
}

type testAddress struct {
	Street  string `json:"street" validate:"required"`
	City    string `json:"city" validate:"required,alpha"`
	ZipCode string `json:"zip_code" validate:"required,len=5,numeric"`
}

func TestValidator_Validate_ValidStruct(t *testing.T) {
	v := validator.New()

	user := testUser{
		Email:    "test@example.com",
		Name:     "John Doe",
		Age:      30,
		Password: "password123",
		Role:     "admin",
	}

	err := v.Validate(user)
	if err != nil {
		t.Errorf("expected no error for valid struct, got: %v", err)
	}
}

func TestValidator_Validate_RequiredField(t *testing.T) {
	v := validator.New()

	user := testUser{
		Email:    "", // missing required
		Name:     "John",
		Age:      30,
		Password: "password123",
		Role:     "user",
	}

	err := v.Validate(user)
	if err == nil {
		t.Fatal("expected error for missing required field")
	}

	validationErrs, ok := err.(validator.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors type, got %T", err)
	}

	if len(validationErrs) == 0 {
		t.Fatal("expected at least one validation error")
	}

	// Check that error message mentions "required"
	errStr := validationErrs.Error()
	if !strings.Contains(errStr, "required") {
		t.Errorf("error message should contain 'required', got: %s", errStr)
	}
}

func TestValidator_Validate_EmailFormat(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{"valid email", "test@example.com", false},
		{"valid email with subdomain", "test@mail.example.com", false},
		{"invalid - no @", "testexample.com", true},
		{"invalid - no domain", "test@", true},
		{"invalid - spaces", "test @example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := testUser{
				Email:    tt.email,
				Name:     "John",
				Age:      30,
				Password: "password123",
				Role:     "user",
			}

			err := v.Validate(user)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_MinLength(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid - exactly min", "12345678", false},
		{"valid - above min", "123456789", false},
		{"invalid - below min", "1234567", true},
		{"invalid - empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := testUser{
				Email:    "test@example.com",
				Name:     "John",
				Age:      30,
				Password: tt.password,
				Role:     "user",
			}

			err := v.Validate(user)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_MaxLength(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		nameVal string
		wantErr bool
	}{
		{"valid - below max", "John", false},
		{"valid - exactly max", strings.Repeat("a", 50), false},
		{"invalid - above max", strings.Repeat("a", 51), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := testUser{
				Email:    "test@example.com",
				Name:     tt.nameVal,
				Age:      30,
				Password: "password123",
				Role:     "user",
			}

			err := v.Validate(user)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_Range(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		age     int
		wantErr bool
	}{
		{"valid - zero", 0, false},
		{"valid - middle", 50, false},
		{"valid - max", 150, false},
		{"invalid - negative", -1, true},
		{"invalid - above max", 151, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := testUser{
				Email:    "test@example.com",
				Name:     "John",
				Age:      tt.age,
				Password: "password123",
				Role:     "user",
			}

			err := v.Validate(user)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_OneOf(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		role    string
		wantErr bool
	}{
		{"valid - admin", "admin", false},
		{"valid - user", "user", false},
		{"valid - guest", "guest", false},
		{"invalid - unknown", "superadmin", true},
		{"invalid - empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := testUser{
				Email:    "test@example.com",
				Name:     "John",
				Age:      30,
				Password: "password123",
				Role:     tt.role,
			}

			err := v.Validate(user)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_Alpha(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		city    string
		wantErr bool
	}{
		{"valid - letters only", "NewYork", false},
		{"invalid - with numbers", "City123", true},
		{"invalid - with spaces", "New York", true},
		{"invalid - with special chars", "City!", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr := testAddress{
				Street:  "123 Main St",
				City:    tt.city,
				ZipCode: "12345",
			}

			err := v.Validate(addr)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_Numeric(t *testing.T) {
	v := validator.New()

	tests := []struct {
		name    string
		zipCode string
		wantErr bool
	}{
		{"valid - numbers only", "12345", false},
		{"invalid - with letters", "1234a", true},
		{"invalid - wrong length", "1234", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr := testAddress{
				Street:  "123 Main St",
				City:    "Boston",
				ZipCode: tt.zipCode,
			}

			err := v.Validate(addr)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_Validate_MultipleErrors(t *testing.T) {
	v := validator.New()

	user := testUser{
		Email:    "invalid-email", // invalid
		Name:     "J",             // too short
		Age:      200,             // out of range
		Password: "short",         // too short
		Role:     "invalid",       // not in oneof
	}

	err := v.Validate(user)
	if err == nil {
		t.Fatal("expected multiple validation errors")
	}

	validationErrs, ok := err.(validator.ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors type, got %T", err)
	}

	// Should have multiple errors
	if len(validationErrs) < 4 {
		t.Errorf("expected at least 4 validation errors, got %d", len(validationErrs))
	}
}

func TestValidationErrors_Error(t *testing.T) {
	t.Run("empty errors", func(t *testing.T) {
		var errs validator.ValidationErrors
		if got := errs.Error(); got != "validation failed" {
			t.Errorf("Error() = %q, want %q", got, "validation failed")
		}
	})

	t.Run("single error", func(t *testing.T) {
		errs := validator.ValidationErrors{
			{Field: "email", Message: "this field is required"},
		}
		expected := "email: this field is required"
		if got := errs.Error(); got != expected {
			t.Errorf("Error() = %q, want %q", got, expected)
		}
	})

	t.Run("multiple errors", func(t *testing.T) {
		errs := validator.ValidationErrors{
			{Field: "email", Message: "this field is required"},
			{Field: "name", Message: "must be at least 2 characters"},
		}
		got := errs.Error()
		if !strings.Contains(got, "email") || !strings.Contains(got, "name") {
			t.Errorf("Error() should contain both field names, got: %s", got)
		}
		if !strings.Contains(got, "; ") {
			t.Errorf("Error() should separate errors with '; ', got: %s", got)
		}
	})
}

func TestValidator_New_Singleton(t *testing.T) {
	// Multiple calls to New should return validators using the same underlying instance
	v1 := validator.New()
	v2 := validator.New()

	// Both should work identically
	user := testUser{
		Email:    "test@example.com",
		Name:     "John",
		Age:      30,
		Password: "password123",
		Role:     "user",
	}

	err1 := v1.Validate(user)
	err2 := v2.Validate(user)

	if (err1 == nil) != (err2 == nil) {
		t.Error("both validators should produce same result")
	}
}

func TestValidator_Validate_PointerStruct(t *testing.T) {
	v := validator.New()

	user := &testUser{
		Email:    "test@example.com",
		Name:     "John",
		Age:      30,
		Password: "password123",
		Role:     "user",
	}

	err := v.Validate(user)
	if err != nil {
		t.Errorf("expected no error for valid pointer struct, got: %v", err)
	}
}

func TestValidator_JSONFieldNames(t *testing.T) {
	v := validator.New()

	// Test that JSON tag names are used in error messages
	type testStruct struct {
		EmailAddress string `json:"email_address" validate:"required"`
	}

	err := v.Validate(testStruct{})
	if err == nil {
		t.Fatal("expected validation error")
	}

	errStr := err.Error()
	// Should use JSON tag name "email_address" not struct field name "EmailAddress"
	if !strings.Contains(errStr, "email_address") {
		t.Errorf("error should use JSON field name, got: %s", errStr)
	}
}
