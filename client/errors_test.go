package client

import (
	"errors"
	"fmt"
	"testing"
)

func TestAPIErrorWithoutInnerError(t *testing.T) {
	err := &APIError{
		StatusCode: 401,
		Message:    "Unauthorized",
	}
	expected := "speechmatics API error (HTTP 401): Unauthorized"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestAPIErrorWithInnerError(t *testing.T) {
	inner := fmt.Errorf("connection refused")
	err := &APIError{
		StatusCode: 500,
		Message:    "Internal Server Error",
		Err:        inner,
	}
	expected := "speechmatics API error (HTTP 500): Internal Server Error: connection refused"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestAPIErrorUnwrapReturnsInnerError(t *testing.T) {
	inner := fmt.Errorf("timeout")
	err := &APIError{
		StatusCode: 504,
		Message:    "Gateway Timeout",
		Err:        inner,
	}
	unwrapped := err.Unwrap()
	if unwrapped != inner {
		t.Errorf("expected Unwrap() to return inner error %v, got %v", inner, unwrapped)
	}
}

func TestAPIErrorUnwrapReturnsNilWhenNoInnerError(t *testing.T) {
	err := &APIError{
		StatusCode: 404,
		Message:    "Not Found",
	}
	unwrapped := err.Unwrap()
	if unwrapped != nil {
		t.Errorf("expected Unwrap() to return nil, got %v", unwrapped)
	}
}

func TestAPIErrorErrorsAs(t *testing.T) {
	inner := fmt.Errorf("bad request body")
	apiErr := &APIError{
		StatusCode: 400,
		Message:    "Bad Request",
		Err:        inner,
	}
	// Wrap the APIError in another error layer
	wrapped := fmt.Errorf("request failed: %w", apiErr)

	var target *APIError
	if !errors.As(wrapped, &target) {
		t.Fatal("errors.As should find *APIError in the chain")
	}
	if target.StatusCode != 400 {
		t.Errorf("expected StatusCode 400, got %d", target.StatusCode)
	}
	if target.Message != "Bad Request" {
		t.Errorf("expected Message %q, got %q", "Bad Request", target.Message)
	}
}

func TestAPIErrorErrorsIs(t *testing.T) {
	sentinel := fmt.Errorf("sentinel error")
	apiErr := &APIError{
		StatusCode: 503,
		Message:    "Service Unavailable",
		Err:        sentinel,
	}
	// errors.Is should traverse the Unwrap chain and find the sentinel
	if !errors.Is(apiErr, sentinel) {
		t.Fatal("errors.Is should find sentinel error through APIError.Unwrap()")
	}
}

func TestAPIErrorErrorsIsWithWrappedAPIError(t *testing.T) {
	sentinel := fmt.Errorf("root cause")
	apiErr := &APIError{
		StatusCode: 502,
		Message:    "Bad Gateway",
		Err:        sentinel,
	}
	// Wrap the APIError in another layer and verify errors.Is still works
	wrapped := fmt.Errorf("outer: %w", apiErr)
	if !errors.Is(wrapped, sentinel) {
		t.Fatal("errors.Is should find sentinel through wrapped APIError chain")
	}
}

func TestWebSocketCloseErrorFormat(t *testing.T) {
	err := &WebSocketCloseError{
		Code:   4001,
		Type:   "not_authorised",
		Reason: "Invalid API key",
	}
	expected := "speechmatics WebSocket closed (code 4001, type not_authorised): Invalid API key"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestWebSocketCloseErrorQuotaExceeded(t *testing.T) {
	err := &WebSocketCloseError{
		Code:   4003,
		Type:   "quota_exceeded",
		Reason: "Monthly quota exceeded",
	}
	expected := "speechmatics WebSocket closed (code 4003, type quota_exceeded): Monthly quota exceeded"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestAPIErrorSatisfiesErrorInterface(t *testing.T) {
	var _ error = &APIError{}
}

func TestWebSocketCloseErrorSatisfiesErrorInterface(t *testing.T) {
	var _ error = &WebSocketCloseError{}
}

func TestAPIErrorVariousStatusCodes(t *testing.T) {
	tests := []struct {
		statusCode int
		message    string
		expected   string
	}{
		{429, "Too Many Requests", "speechmatics API error (HTTP 429): Too Many Requests"},
		{403, "Forbidden", "speechmatics API error (HTTP 403): Forbidden"},
		{422, "Unprocessable Entity", "speechmatics API error (HTTP 422): Unprocessable Entity"},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("HTTP_%d", tc.statusCode), func(t *testing.T) {
			err := &APIError{StatusCode: tc.statusCode, Message: tc.message}
			if err.Error() != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, err.Error())
			}
		})
	}
}
