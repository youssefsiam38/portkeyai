package tests

import (
	"errors"
	"testing"

	"github.com/youssefsiam38/portkeyai"
)

func TestAPIError(t *testing.T) {
	err := &portkeyai.APIError{
		StatusCode: 429,
		Message:    "Rate limit exceeded",
		RequestID:  "req-123",
	}

	expectedMsg := "portkey: status 429: Rate limit exceeded (request_id: req-123)"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}

	if !err.IsRetryable() {
		t.Error("Expected 429 error to be retryable")
	}
}

func TestAPIErrorRetryable(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantRetry  bool
	}{
		{"429 Too Many Requests", 429, true},
		{"500 Internal Server Error", 500, true},
		{"502 Bad Gateway", 502, true},
		{"503 Service Unavailable", 503, true},
		{"504 Gateway Timeout", 504, true},
		{"400 Bad Request", 400, false},
		{"401 Unauthorized", 401, false},
		{"403 Forbidden", 403, false},
		{"404 Not Found", 404, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &portkeyai.APIError{
				StatusCode: tt.statusCode,
				Message:    "Test error",
			}
			if err.IsRetryable() != tt.wantRetry {
				t.Errorf("Expected IsRetryable() = %v, got %v", tt.wantRetry, err.IsRetryable())
			}
		})
	}
}

func TestNetworkError(t *testing.T) {
	originalErr := errors.New("connection refused")
	err := &portkeyai.NetworkError{
		Err: originalErr,
	}

	if !errors.Is(err, originalErr) {
		t.Error("Expected NetworkError to wrap original error")
	}

	if !err.IsRetryable() {
		t.Error("Expected network errors to be retryable")
	}
}

func TestValidationError(t *testing.T) {
	err := &portkeyai.ValidationError{
		Field:   "APIKey",
		Message: "API key is required",
	}

	expectedMsg := "portkey: validation error: APIKey: API key is required"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}

	if err.IsRetryable() {
		t.Error("Expected validation errors to not be retryable")
	}
}
