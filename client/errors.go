package client

import "fmt"

// APIError represents an error response from the Speechmatics HTTP API.
// It implements the error interface and wraps an optional inner error
// for error chaining with errors.Is/errors.As.
type APIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Message is the human-readable error message from the API.
	Message string
	// Err is the wrapped inner error (if any) for error chaining.
	Err error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("speechmatics API error (HTTP %d): %s: %v", e.StatusCode, e.Message, e.Err)
	}
	return fmt.Sprintf("speechmatics API error (HTTP %d): %s", e.StatusCode, e.Message)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

// WebSocketCloseError represents a WebSocket close event with a typed close code
// from the Speechmatics real-time API.
type WebSocketCloseError struct {
	// Code is the WebSocket close code (e.g., 4001, 4003).
	Code int
	// Type is the close type from the API (e.g., "not_authorised", "quota_exceeded").
	Type string
	// Reason is the human-readable close reason.
	Reason string
}

func (e *WebSocketCloseError) Error() string {
	return fmt.Sprintf("speechmatics WebSocket closed (code %d, type %s): %s", e.Code, e.Type, e.Reason)
}
