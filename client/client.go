package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jsgoecke/speechmatics-go/models"
)

// AuthError represents an authentication error from the API
type AuthError struct {
	Message string
	Code    int
	Err     error
}

// Error implements the error interface for AuthError
func (e *AuthError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("authentication error (%d): %s - %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("authentication error (%d): %s", e.Code, e.Message)
}

// Unwrap implements the errors.Unwrap interface
func (e *AuthError) Unwrap() error {
	return e.Err
}

// Client represents the Speechmatics API client
type Client struct {
	apiKey           string
	baseURL          string
	authURL          string
	httpClient       *http.Client
	token            *models.AuthToken
	tokenMutex       sync.RWMutex
	refreshThreshold time.Duration
}

// NewClient creates a new Speechmatics API client
func NewClient(config models.ConnectionSettings) *Client {
	// If API key is empty, try to get it from environment variable
	if config.APIKey == "" {
		config.APIKey = os.Getenv("SPEECHMATICS_API_KEY")
	}

	// Set default base URL if not provided
	if config.BaseURL == "" {
		config.BaseURL = "https://api.speechmatics.com"
	}

	// Set default auth URL if not provided
	if config.AuthURL == "" {
		config.AuthURL = config.BaseURL + "/auth/token"
	}

	// Set default token refresh threshold if not provided
	if config.TokenRefreshThreshold == 0 {
		config.TokenRefreshThreshold = 5 * time.Minute
	}

	return &Client{
		apiKey:           config.APIKey,
		baseURL:          config.BaseURL,
		authURL:          config.AuthURL,
		httpClient:       &http.Client{Timeout: 30 * time.Second},
		refreshThreshold: config.TokenRefreshThreshold,
	}
}

// WithCustomHTTPClient sets a custom HTTP client for the Speechmatics client
func (c *Client) WithCustomHTTPClient(httpClient *http.Client) *Client {
	c.httpClient = httpClient
	return c
}

// getAuthToken requests a new auth token from the Speechmatics API
func (c *Client) getAuthToken(ctx context.Context) (*models.AuthToken, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.authURL, nil)
	if err != nil {
		return nil, &AuthError{
			Message: "Failed to create auth token request",
			Code:    http.StatusInternalServerError,
			Err:     err,
		}
	}

	// Add API key as Authorization header
	req.Header.Set("Authorization", "Basic "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &AuthError{
			Message: "Failed to execute auth token request",
			Code:    http.StatusInternalServerError,
			Err:     err,
		}
	}
	defer resp.Body.Close()

	// Check for non-2xx responses
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errMsg string
		body, readErr := io.ReadAll(resp.Body)
		if readErr == nil {
			errMsg = string(body)
		} else {
			errMsg = "Unknown error occurred"
		}

		return nil, &AuthError{
			Message: errMsg,
			Code:    resp.StatusCode,
		}
	}

	// Parse the token response
	var token models.AuthToken
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, &AuthError{
			Message: "Failed to parse auth token response",
			Code:    http.StatusInternalServerError,
			Err:     err,
		}
	}

	// Set the token as valid
	token.IsValid = true
	return &token, nil
}

// ensureValidToken ensures that the client has a valid authentication token
func (c *Client) ensureValidToken(ctx context.Context) error {
	// First check if we need a new token with a read lock
	c.tokenMutex.RLock()
	needsNewToken := c.token == nil || c.token.IsExpired(c.refreshThreshold)
	c.tokenMutex.RUnlock()

	// If we need a new token, acquire a write lock and refresh
	if needsNewToken {
		c.tokenMutex.Lock()
		defer c.tokenMutex.Unlock()

		// Double-check after acquiring the write lock
		if c.token == nil || c.token.IsExpired(c.refreshThreshold) {
			newToken, err := c.getAuthToken(ctx)
			if err != nil {
				return err
			}
			c.token = newToken
		}
	}

	return nil
}

// BatchTranscription represents a batch transcription job
type BatchTranscription struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// StartBatchTranscription starts a new batch transcription job
func (c *Client) StartBatchTranscription(ctx context.Context, audioFilePath string, config models.BatchTranscriptionConfig) (*BatchTranscription, error) {
	// First ensure we have a valid authentication token
	if err := c.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	// This is a placeholder implementation with auth token
	// In a real implementation, this would:
	// 1. Upload the audio file
	// 2. Send the transcription config
	// 3. Start the job with proper authentication

	// For now, returning a mock response
	return &BatchTranscription{
		ID:     "batch-job-123",
		Status: "running",
	}, nil
}

// GetBatchTranscriptionStatus gets the status of a batch transcription job
func (c *Client) GetBatchTranscriptionStatus(ctx context.Context, jobID string) (*BatchTranscription, error) {
	// First ensure we have a valid authentication token
	if err := c.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	// This is a placeholder implementation with auth token
	// In a real implementation, this would make an authenticated API request to check job status
	return &BatchTranscription{
		ID:     jobID,
		Status: "completed",
	}, nil
}

// GetBatchTranscriptionResult gets the result of a completed batch transcription job
func (c *Client) GetBatchTranscriptionResult(ctx context.Context, jobID string) (*TranscriptionResult, error) {
	// First ensure we have a valid authentication token
	if err := c.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	// This is a placeholder implementation with auth token
	// In a real implementation, this would fetch the transcription results via an authenticated API request
	return &TranscriptionResult{
		Text:     "This is a sample transcription.",
		Language: "en",
		Duration: 60.5,
	}, nil
}

// RealtimeTranscription represents a real-time transcription session
type RealtimeTranscription struct {
	conn *websocket.Conn
}

// StartRealtimeTranscription starts a new real-time transcription session
func (c *Client) StartRealtimeTranscription(ctx context.Context, config models.RealtimeTranscriptionConfig, callback func(string)) (*RealtimeTranscription, error) {
	// First ensure we have a valid authentication token
	if err := c.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	// This is a placeholder implementation with auth token
	// In a real implementation, this would:
	// 1. Establish an authenticated WebSocket connection using the Bearer token
	// 2. Configure the session with the provided config
	// 3. Set up message handling with the callback function
	return &RealtimeTranscription{}, nil
}

// SendAudio sends audio data for real-time transcription
func (rt *RealtimeTranscription) SendAudio(audioData []byte) error {
	// This is a placeholder implementation
	// In a real implementation, this would send audio data over WebSocket
	return nil
}

// Close closes the real-time transcription session
func (rt *RealtimeTranscription) Close() error {
	// This is a placeholder implementation
	// In a real implementation, this would close the WebSocket connection
	return nil
}

// TranscriptionResult represents the result of a transcription
type TranscriptionResult struct {
	Text     string  `json:"text"`
	Language string  `json:"language"`
	Duration float64 `json:"duration"`
}

// makeAuthenticatedRequest is a helper method to make authenticated HTTP requests
func (c *Client) makeAuthenticatedRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	// Ensure we have a valid authentication token
	if err := c.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	// Create the request
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	c.tokenMutex.RLock()
	token := c.token.Token
	c.tokenMutex.RUnlock()

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// Execute the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	// Check for auth-related errors
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, &AuthError{
			Message: string(body),
			Code:    resp.StatusCode,
		}
	}

	return resp, nil
}
