package auth_test

import (
	"context"
	"testing"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/deps"
	"ride-hail/internal/shared/config"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/sqlc"
)

// TestIntegration_PassengerSignUpAndLogin tests complete passenger authentication flow
func TestIntegration_PassengerSignUpAndLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(deps.WithPostgres(ctx, *cfg))
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer infra.Pool.Close()

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)

	// Test Sign Up
	email := "passenger_test_" + time.Now().Format("20060102150405") + "@example.com"
	password := "SecurePass123!"

	registerInput := auth.RegisterInput{
		Email:    email,
		Password: password,
		Attrs: map[string]string{
			"name":  "Test Passenger",
			"phone": "+77771234567",
		},
	}

	token, err := authService.SignUp(ctx, registerInput, core.UserRolePassenger)
	if err != nil {
		t.Fatalf("SignUp failed: %v", err)
	}

	if token == "" {
		t.Fatal("Token should not be empty")
	}

	// Verify token contains correct claims
	claims, err := authService.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}

	if claims.Email != email {
		t.Errorf("Expected email %s, got %s", email, claims.Email)
	}

	if claims.Role != core.UserRolePassenger.String() {
		t.Errorf("Expected role %s, got %s", core.UserRolePassenger.String(), claims.Role)
	}

	// Test Log In with correct credentials
	loginInput := auth.LoginInput{
		Email:    email,
		Password: password,
	}

	loginToken, err := authService.LogIn(ctx, loginInput)
	if err != nil {
		t.Fatalf("LogIn failed: %v", err)
	}

	if loginToken == "" {
		t.Fatal("Login token should not be empty")
	}

	// Verify login token
	loginClaims, err := authService.ParseToken(loginToken)
	if err != nil {
		t.Fatalf("ParseToken for login failed: %v", err)
	}

	if loginClaims.Email != email {
		t.Errorf("Login: Expected email %s, got %s", email, loginClaims.Email)
	}

	// Test Log In with incorrect password
	wrongLoginInput := auth.LoginInput{
		Email:    email,
		Password: "WrongPassword123!",
	}

	_, err = authService.LogIn(ctx, wrongLoginInput)
	if err != auth.ErrInvalidCredentials {
		t.Errorf("Expected ErrInvalidCredentials, got %v", err)
	}

	t.Logf("✓ Passenger authentication test passed for %s", email)
}

// TestIntegration_DriverSignUpAndLogin tests complete driver authentication flow
func TestIntegration_DriverSignUpAndLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(deps.WithPostgres(ctx, *cfg))
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer infra.Pool.Close()

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)

	// Test Sign Up
	email := "driver_test_" + time.Now().Format("20060102150405") + "@example.com"
	password := "DriverPass123!"

	registerInput := auth.RegisterInput{
		Email:    email,
		Password: password,
		Attrs: map[string]string{
			"name":  "Test Driver",
			"phone": "+77779876543",
		},
	}

	token, err := authService.SignUp(ctx, registerInput, core.UserRoleDriver)
	if err != nil {
		t.Fatalf("SignUp failed: %v", err)
	}

	if token == "" {
		t.Fatal("Token should not be empty")
	}

	// Verify token contains correct claims
	claims, err := authService.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}

	if claims.Role != core.UserRoleDriver.String() {
		t.Errorf("Expected role %s, got %s", core.UserRoleDriver.String(), claims.Role)
	}

	// Test Log In
	loginInput := auth.LoginInput{
		Email:    email,
		Password: password,
	}

	loginToken, err := authService.LogIn(ctx, loginInput)
	if err != nil {
		t.Fatalf("LogIn failed: %v", err)
	}

	if loginToken == "" {
		t.Fatal("Login token should not be empty")
	}

	t.Logf("✓ Driver authentication test passed for %s", email)
}

// TestIntegration_AdminSignUpAndLogin tests complete admin authentication flow
func TestIntegration_AdminSignUpAndLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(deps.WithPostgres(ctx, *cfg))
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer infra.Pool.Close()

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)

	// Test Sign Up
	email := "admin_test_" + time.Now().Format("20060102150405") + "@example.com"
	password := "AdminPass123!"

	registerInput := auth.RegisterInput{
		Email:    email,
		Password: password,
		Attrs: map[string]string{
			"name": "Test Admin",
		},
	}

	token, err := authService.SignUp(ctx, registerInput, core.UserRoleAdmin)
	if err != nil {
		t.Fatalf("SignUp failed: %v", err)
	}

	if token == "" {
		t.Fatal("Token should not be empty")
	}

	// Verify token contains correct claims
	claims, err := authService.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}

	if claims.Role != core.UserRoleAdmin.String() {
		t.Errorf("Expected role %s, got %s", core.UserRoleAdmin.String(), claims.Role)
	}

	// Test Log In
	loginInput := auth.LoginInput{
		Email:    email,
		Password: password,
	}

	loginToken, err := authService.LogIn(ctx, loginInput)
	if err != nil {
		t.Fatalf("LogIn failed: %v", err)
	}

	if loginToken == "" {
		t.Fatal("Login token should not be empty")
	}

	t.Logf("✓ Admin authentication test passed for %s", email)
}

// TestIntegration_InvalidTokenParsing tests token parsing with invalid tokens
func TestIntegration_InvalidTokenParsing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	infra, err := deps.NewInfraDeps(deps.WithPostgres(ctx, *cfg))
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer infra.Pool.Close()

	queries := sqlc.New(infra.Pool)
	authService := auth.NewAuthService(*queries)

	// Test with invalid token
	_, err = authService.ParseToken("invalid.token.here")
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}

	// Test with empty token
	_, err = authService.ParseToken("")
	if err == nil {
		t.Error("Expected error for empty token, got nil")
	}

	t.Log("✓ Invalid token parsing test passed")
}
