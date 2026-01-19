package client

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/naruneph/go-micro/api/authv1"
)

// AuthGRPCClient handles gRPC communication with the auth service
type AuthGRPCClient struct {
	conn   *grpc.ClientConn
	client authv1.AuthServiceClient
}

// NewAuthGRPCClient creates a new gRPC auth client
func NewAuthGRPCClient(addr string) (*AuthGRPCClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	return &AuthGRPCClient{
		conn:   conn,
		client: authv1.NewAuthServiceClient(conn),
	}, nil
}

// Close closes the gRPC connection
func (c *AuthGRPCClient) Close() error {
	return c.conn.Close()
}

// GRPCAuthRequest represents an authentication request.
type GRPCAuthRequest struct {
	Email    string
	Password string
}

// AuthenticateResult represents the result of authentication
type AuthenticateResult struct {
	Success   bool
	Message   string
	UserID    int64
	Email     string
	FirstName string
	LastName  string
	Active    bool
}

// Authenticate sends an authentication request via gRPC
func (c *AuthGRPCClient) Authenticate(ctx context.Context, req GRPCAuthRequest) (*AuthenticateResult, error) {
	resp, err := c.client.Authenticate(ctx, &authv1.AuthenticateRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, fmt.Errorf("gRPC authenticate failed: %w", err)
	}

	result := &AuthenticateResult{
		Success: resp.GetSuccess(),
		Message: resp.GetMessage(),
	}

	if resp.GetUser() != nil {
		result.UserID = resp.GetUser().GetId()
		result.Email = resp.GetUser().GetEmail()
		result.FirstName = resp.GetUser().GetFirstName()
		result.LastName = resp.GetUser().GetLastName()
		result.Active = resp.GetUser().GetActive()
	}

	return result, nil
}

// GetUser retrieves a user by ID via gRPC
func (c *AuthGRPCClient) GetUser(ctx context.Context, id int64) (*AuthenticateResult, error) {
	resp, err := c.client.GetUser(ctx, &authv1.GetUserRequest{Id: id})
	if err != nil {
		return nil, fmt.Errorf("gRPC get user failed: %w", err)
	}

	user := resp.GetUser()
	return &AuthenticateResult{
		Success:   true,
		UserID:    user.GetId(),
		Email:     user.GetEmail(),
		FirstName: user.GetFirstName(),
		LastName:  user.GetLastName(),
		Active:    user.GetActive(),
	}, nil
}

// CreateUser creates a new user via gRPC
func (c *AuthGRPCClient) CreateUser(ctx context.Context, email, firstName, lastName, password string) (*AuthenticateResult, error) {
	resp, err := c.client.CreateUser(ctx, &authv1.CreateUserRequest{
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Password:  password,
	})
	if err != nil {
		return nil, fmt.Errorf("gRPC create user failed: %w", err)
	}

	user := resp.GetUser()
	return &AuthenticateResult{
		Success:   true,
		UserID:    user.GetId(),
		Email:     user.GetEmail(),
		FirstName: user.GetFirstName(),
		LastName:  user.GetLastName(),
		Active:    user.GetActive(),
	}, nil
}
