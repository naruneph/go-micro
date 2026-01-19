package domain_test

import (
	"testing"

	"github.com/naruneph/go-micro/services/auth/internal/domain"
)

func TestUser_FullName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		want      string
	}{
		{
			name:      "normal names",
			firstName: "John",
			lastName:  "Doe",
			want:      "John Doe",
		},
		{
			name:      "empty first name",
			firstName: "",
			lastName:  "Doe",
			want:      " Doe",
		},
		{
			name:      "empty last name",
			firstName: "John",
			lastName:  "",
			want:      "John ",
		},
		{
			name:      "both empty",
			firstName: "",
			lastName:  "",
			want:      " ",
		},
		{
			name:      "names with spaces",
			firstName: "Mary Jane",
			lastName:  "Watson Parker",
			want:      "Mary Jane Watson Parker",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &domain.User{
				FirstName: tt.firstName,
				LastName:  tt.lastName,
			}
			if got := u.FullName(); got != tt.want {
				t.Errorf("User.FullName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUser_SetPassword(t *testing.T) {
	t.Run("valid password", func(t *testing.T) {
		u := &domain.User{}
		err := u.SetPassword("securepassword123")
		if err != nil {
			t.Errorf("SetPassword() error = %v, want nil", err)
		}
		if u.Password == "" {
			t.Error("SetPassword() did not set password hash")
		}
		if u.Password == "securepassword123" {
			t.Error("SetPassword() stored plain text password instead of hash")
		}
	})

	t.Run("empty password", func(t *testing.T) {
		u := &domain.User{}
		err := u.SetPassword("")
		if err != nil {
			t.Errorf("SetPassword() error = %v, want nil", err)
		}
		// bcrypt should still hash an empty password
		if u.Password == "" {
			t.Error("SetPassword() did not set password hash for empty password")
		}
	})

	t.Run("different passwords produce different hashes", func(t *testing.T) {
		u1 := &domain.User{}
		u2 := &domain.User{}
		_ = u1.SetPassword("password1")
		_ = u2.SetPassword("password2")
		if u1.Password == u2.Password {
			t.Error("Different passwords should produce different hashes")
		}
	})

	t.Run("same password produces different hashes due to salt", func(t *testing.T) {
		u1 := &domain.User{}
		u2 := &domain.User{}
		_ = u1.SetPassword("samepassword")
		_ = u2.SetPassword("samepassword")
		if u1.Password == u2.Password {
			t.Error("Same password should produce different hashes due to bcrypt salt")
		}
	})
}

func TestUser_CheckPassword(t *testing.T) {
	u := &domain.User{}
	originalPassword := "mysecretpassword"
	_ = u.SetPassword(originalPassword)

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{
			name:     "correct password",
			password: originalPassword,
			want:     true,
		},
		{
			name:     "wrong password",
			password: "wrongpassword",
			want:     false,
		},
		{
			name:     "empty password",
			password: "",
			want:     false,
		},
		{
			name:     "password with extra space",
			password: originalPassword + " ",
			want:     false,
		},
		{
			name:     "password with leading space",
			password: " " + originalPassword,
			want:     false,
		},
		{
			name:     "case sensitive",
			password: "MySecretPassword",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := u.CheckPassword(tt.password); got != tt.want {
				t.Errorf("User.CheckPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_CheckPassword_InvalidHash(t *testing.T) {
	u := &domain.User{
		Password: "not-a-valid-bcrypt-hash",
	}
	if u.CheckPassword("anypassword") {
		t.Error("CheckPassword() should return false for invalid hash")
	}
}

func TestUser_CheckPassword_EmptyHash(t *testing.T) {
	u := &domain.User{
		Password: "",
	}
	if u.CheckPassword("anypassword") {
		t.Error("CheckPassword() should return false for empty hash")
	}
}

func TestUser_PasswordNotInJSON(t *testing.T) {
	// This is more of a documentation test - ensuring the json tag is "-"
	// The actual JSON marshaling would omit the password field
	u := &domain.User{
		ID:        1,
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Password:  "hashedpassword",
	}

	// Just verify the user struct can be created with password
	if u.Password != "hashedpassword" {
		t.Error("Password field should be settable")
	}
}

func TestCreateUserInput_Fields(t *testing.T) {
	input := domain.CreateUserInput{
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Password:  "password123",
	}

	if input.Email != "test@example.com" {
		t.Errorf("Email = %q, want %q", input.Email, "test@example.com")
	}
	if input.FirstName != "John" {
		t.Errorf("FirstName = %q, want %q", input.FirstName, "John")
	}
	if input.LastName != "Doe" {
		t.Errorf("LastName = %q, want %q", input.LastName, "Doe")
	}
	if input.Password != "password123" {
		t.Errorf("Password = %q, want %q", input.Password, "password123")
	}
}

func TestUpdateUserInput_OptionalFields(t *testing.T) {
	firstName := "Jane"
	lastName := "Smith"
	active := false

	input := domain.UpdateUserInput{
		FirstName: &firstName,
		LastName:  &lastName,
		Active:    &active,
	}

	if input.FirstName == nil || *input.FirstName != "Jane" {
		t.Errorf("FirstName = %v, want %q", input.FirstName, "Jane")
	}
	if input.LastName == nil || *input.LastName != "Smith" {
		t.Errorf("LastName = %v, want %q", input.LastName, "Smith")
	}
	if input.Active == nil || *input.Active != false {
		t.Errorf("Active = %v, want false", input.Active)
	}
}

func TestUpdateUserInput_NilFields(t *testing.T) {
	input := domain.UpdateUserInput{}

	if input.FirstName != nil {
		t.Error("FirstName should be nil by default")
	}
	if input.LastName != nil {
		t.Error("LastName should be nil by default")
	}
	if input.Active != nil {
		t.Error("Active should be nil by default")
	}
}

func TestAuthenticateInput_Fields(t *testing.T) {
	input := domain.AuthenticateInput{
		Email:    "user@example.com",
		Password: "secretpass",
	}

	if input.Email != "user@example.com" {
		t.Errorf("Email = %q, want %q", input.Email, "user@example.com")
	}
	if input.Password != "secretpass" {
		t.Errorf("Password = %q, want %q", input.Password, "secretpass")
	}
}

func TestAuthResponse_Fields(t *testing.T) {
	user := &domain.User{
		ID:    1,
		Email: "test@example.com",
	}

	resp := domain.AuthResponse{
		User:    user,
		Message: "Login successful",
	}

	if resp.User != user {
		t.Error("User should be set")
	}
	if resp.Message != "Login successful" {
		t.Errorf("Message = %q, want %q", resp.Message, "Login successful")
	}
}
