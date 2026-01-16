package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestSanitizer_IntegrationWithLogger(t *testing.T) {
	// Create a buffer to capture log output
	var buf bytes.Buffer
	
	// Create a logger with sanitization
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	
	wrapper := &HandlerMiddleware{
		log:       handler,
		sanitizer: NewSanitizer(),
	}
	
	logger := slog.New(wrapper)
	ctx := context.Background()

	// Test 1: Log message with password
	logger.InfoContext(ctx, "User signup: email=test@test.com password=secret123 name=John")
	output := buf.String()
	
	if strings.Contains(output, "secret123") {
		t.Errorf("Password 'secret123' was not sanitized in log output")
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Errorf("Expected [REDACTED] marker in log output, got: %s", output)
	}
	buf.Reset()

	// Test 2: Log message with Bearer token
	logger.InfoContext(ctx, "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abc")
	output = buf.String()
	
	if strings.Contains(output, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9") {
		t.Errorf("JWT token was not sanitized in log output")
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Errorf("Expected [REDACTED] marker for token in log output")
	}
	buf.Reset()

	// Test 3: Log message with phone number
	logger.InfoContext(ctx, "User profile: name=John phone=+1-555-123-4567 email=john@test.com")
	output = buf.String()
	
	if strings.Contains(output, "+1-555-123-4567") {
		t.Errorf("Phone number was not sanitized in log output")
	}
	if !strings.Contains(output, "[PHONE_REDACTED]") {
		t.Errorf("Expected [PHONE_REDACTED] marker in log output")
	}
	buf.Reset()

	// Test 4: Normal log message (should NOT be sanitized)
	logger.InfoContext(ctx, "User 12345 created ride request from coordinates (43.238949, 76.889709)")
	output = buf.String()
	
	if strings.Contains(output, "[REDACTED]") || strings.Contains(output, "[PHONE_REDACTED]") {
		t.Errorf("Normal log message was incorrectly sanitized: %s", output)
	}
	if !strings.Contains(output, "12345") || !strings.Contains(output, "43.238949") {
		t.Errorf("Normal data was incorrectly modified: %s", output)
	}
	buf.Reset()

	// Test 5: API key
	logger.InfoContext(ctx, "Config loaded: database=localhost api_key=sk_test_123456789 port=5432")
	output = buf.String()
	
	if strings.Contains(output, "sk_test_123456789") {
		t.Errorf("API key was not sanitized in log output")
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Errorf("Expected [REDACTED] marker for API key in log output")
	}
	if !strings.Contains(output, "localhost") || !strings.Contains(output, "5432") {
		t.Errorf("Normal config values were incorrectly modified")
	}
}

func TestSanitizer_DoesNotBreakStructuredLogging(t *testing.T) {
	var buf bytes.Buffer
	
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	
	wrapper := &HandlerMiddleware{
		log:       handler,
		sanitizer: NewSanitizer(),
	}
	
	logger := slog.New(wrapper)
	ctx := context.Background()

	// Log with structured attributes
	logger.InfoContext(ctx, "User action with password=secret_password",
		slog.String("user_id", "123"),
		slog.String("action", "login"),
		slog.Float64("latitude", 43.238949),
		slog.Float64("longitude", 76.889709),
	)
	
	output := buf.String()
	
	// Verify structured fields are present
	if !strings.Contains(output, "user_id") {
		t.Errorf("Structured field 'user_id' missing from output")
	}
	if !strings.Contains(output, "123") {
		t.Errorf("Structured field value '123' missing from output")
	}
	if !strings.Contains(output, "latitude") {
		t.Errorf("Structured field 'latitude' missing from output")
	}
	
	// Verify sensitive data in MESSAGE is sanitized
	if strings.Contains(output, "secret_password") {
		t.Errorf("Password in message was not sanitized: %s", output)
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Errorf("Expected [REDACTED] marker for password in message")
	}
	
	// Verify normal numeric data is preserved
	if !strings.Contains(output, "43.238949") {
		t.Errorf("Latitude value was incorrectly modified")
	}
	if !strings.Contains(output, "76.889709") {
		t.Errorf("Longitude value was incorrectly modified")
	}
}
