package portkeyai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// APIError represents an error from the Portkey API.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Type       string `json:"type,omitempty"`
	Code       string `json:"code,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("portkey: status %d: %s (request_id: %s)", e.StatusCode, e.Message, e.RequestID)
	}
	return fmt.Sprintf("portkey: status %d: %s", e.StatusCode, e.Message)
}

// IsRetryable returns true if this error should be retried.
func (e *APIError) IsRetryable() bool {
	// Retry on rate limits and server errors
	return e.StatusCode == http.StatusTooManyRequests ||
		e.StatusCode == http.StatusInternalServerError ||
		e.StatusCode == http.StatusBadGateway ||
		e.StatusCode == http.StatusServiceUnavailable ||
		e.StatusCode == http.StatusGatewayTimeout
}

// NetworkError represents a network-related error.
type NetworkError struct {
	Err error
}

// Error implements the error interface.
func (e *NetworkError) Error() string {
	return fmt.Sprintf("portkey: network error: %v", e.Err)
}

// Unwrap returns the underlying error.
func (e *NetworkError) Unwrap() error {
	return e.Err
}

// IsRetryable returns true since network errors are typically transient.
func (e *NetworkError) IsRetryable() bool {
	return true
}

// ValidationError represents a client-side validation error.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("portkey: validation error: %s: %s", e.Field, e.Message)
}

// IsRetryable returns false since validation errors won't succeed on retry.
func (e *ValidationError) IsRetryable() bool {
	return false
}

// parseAPIError attempts to parse an API error from the response.
func parseAPIError(resp *http.Response) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("failed to read error response: %v", err),
		}
	}

	// Try to parse as JSON error
	var apiErr struct {
		Error *struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Code    string `json:"code"`
		} `json:"error"`
		Message string `json:"message"` // Some APIs return message at root level
	}

	if err := json.Unmarshal(body, &apiErr); err == nil {
		if apiErr.Error != nil {
			return &APIError{
				StatusCode: resp.StatusCode,
				Message:    apiErr.Error.Message,
				Type:       apiErr.Error.Type,
				Code:       apiErr.Error.Code,
				RequestID:  resp.Header.Get("X-Request-Id"),
			}
		}
		if apiErr.Message != "" {
			return &APIError{
				StatusCode: resp.StatusCode,
				Message:    apiErr.Message,
				RequestID:  resp.Header.Get("X-Request-Id"),
			}
		}
	}

	// Fallback to plain text error
	message := string(body)
	if message == "" {
		message = http.StatusText(resp.StatusCode)
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    message,
		RequestID:  resp.Header.Get("X-Request-Id"),
	}
}

// IsRetryableError checks if an error should be retried.
func IsRetryableError(err error) bool {
	type retryable interface {
		IsRetryable() bool
	}

	if r, ok := err.(retryable); ok {
		return r.IsRetryable()
	}

	return false
}
