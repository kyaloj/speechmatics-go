package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

// Default URLs for the Speechmatics API.
const (
	DefaultBatchURL            = "https://asr.api.speechmatics.com/v2"
	DefaultRealtimeURL         = "wss://eu2.rt.speechmatics.com/v2"
	DefaultManagementPlatformURL = "https://mp.speechmatics.com"
)

// Environment variable names for Speechmatics configuration.
const (
	EnvBatchURL = "SPEECHMATICS_BATCH_URL"
	EnvRTURL    = "SPEECHMATICS_RT_URL"
	EnvAPIKey   = "SPEECHMATICS_API_KEY" // #nosec G101 -- environment variable name, not a credential //nolint:gosec
)

// ConnectionSettings holds connection configuration for the Speechmatics API.
// Empty fields fall back to environment variables.
type ConnectionSettings struct {
	// BatchURL is the base URL for the batch API.
	// Falls back to SPEECHMATICS_BATCH_URL env var.
	// Default: "https://asr.api.speechmatics.com/v2"
	BatchURL string

	// RealtimeURL is the base URL for the real-time WebSocket API.
	// Falls back to SPEECHMATICS_RT_URL env var.
	// Default: "wss://eu2.rt.speechmatics.com/v2"
	RealtimeURL string

	// APIKey is the long-lived API key.
	// Falls back to SPEECHMATICS_API_KEY env var.
	APIKey string

	// ManagementPlatformURL is the base URL for JWT generation.
	// Default: "https://mp.speechmatics.com"
	ManagementPlatformURL string
}

// Resolve fills in empty fields from environment variables and defaults.
// Fields that are already set are left unchanged.
func (cs *ConnectionSettings) Resolve() {
	if cs.BatchURL == "" {
		if v := os.Getenv(EnvBatchURL); v != "" {
			cs.BatchURL = v
		} else {
			cs.BatchURL = DefaultBatchURL
		}
	}

	if cs.RealtimeURL == "" {
		if v := os.Getenv(EnvRTURL); v != "" {
			cs.RealtimeURL = v
		} else {
			cs.RealtimeURL = DefaultRealtimeURL
		}
	}

	if cs.APIKey == "" {
		if v := os.Getenv(EnvAPIKey); v != "" {
			cs.APIKey = v
		}
	}

	if cs.ManagementPlatformURL == "" {
		cs.ManagementPlatformURL = DefaultManagementPlatformURL
	}
}

// AuthProvider provides Bearer tokens for API authentication.
// Implementations may return static keys or dynamically refreshed JWTs.
type AuthProvider interface {
	// GetToken returns a valid Bearer token for authenticating API requests.
	// The context allows callers to cancel or set deadlines on token retrieval.
	GetToken(ctx context.Context) (string, error)
}

// NoAuth is an AuthProvider for local appliance usage where no authentication is needed.
// GetToken returns an empty string and nil error, causing the Authorization header to be skipped.
type NoAuth struct{}

// GetToken returns an empty string and nil error for unauthenticated local appliance access.
func (n *NoAuth) GetToken(_ context.Context) (string, error) {
	return "", nil
}

// APIKeyAuth is an AuthProvider that returns a static API key as the Bearer token.
// If APIKey is empty, it falls back to the SPEECHMATICS_API_KEY environment variable.
type APIKeyAuth struct {
	// APIKey is the static API key to use for authentication.
	APIKey string
}

// GetToken returns the API key as the Bearer token.
// If APIKey is empty, it checks the SPEECHMATICS_API_KEY environment variable.
// Returns an error if no API key is available.
func (a *APIKeyAuth) GetToken(_ context.Context) (string, error) {
	key := a.APIKey
	if key == "" {
		key = os.Getenv(EnvAPIKey)
	}
	if key == "" {
		return "", &APIError{
			Message: "no API key provided: set APIKey field or SPEECHMATICS_API_KEY environment variable",
		}
	}
	return key, nil
}

// JWTAuth is an AuthProvider that exchanges a long-lived API key for short-lived
// JWT tokens via the Speechmatics management platform. It caches tokens and
// automatically refreshes them before expiry.
type JWTAuth struct {
	// APIKey is the long-lived API key used to obtain JWTs.
	// Falls back to SPEECHMATICS_API_KEY env var if empty.
	APIKey string

	// ManagementPlatformURL is the base URL for the management platform.
	// Default: "https://mp.speechmatics.com"
	ManagementPlatformURL string

	// TTL is the requested token time-to-live in seconds.
	TTL int

	// Type is the token type to request: "batch" or "rt".
	Type string

	mu          sync.RWMutex
	cachedToken string
	tokenExpiry time.Time
	httpClient  *http.Client
}

// tokenSafetyMargin is the duration before actual expiry at which a token
// is considered expired and will be refreshed.
const tokenSafetyMargin = 30 * time.Second

// jwtResponse represents the JSON response from the management platform
// token endpoint.
type jwtResponse struct {
	KeyValue string `json:"key_value"`
}

// jwtRequest represents the JSON request body for the management platform
// token endpoint.
type jwtRequest struct {
	TTL int `json:"ttl"`
}

// GetToken returns a valid JWT token, using a cached token if available
// or requesting a new one from the management platform.
// It is safe for concurrent use.
func (j *JWTAuth) GetToken(ctx context.Context) (string, error) {
	// Fast path: check cache with read lock.
	j.mu.RLock()
	if j.cachedToken != "" && time.Now().Before(j.tokenExpiry.Add(-tokenSafetyMargin)) {
		token := j.cachedToken
		j.mu.RUnlock()
		return token, nil
	}
	j.mu.RUnlock()

	// Slow path: acquire write lock and refresh.
	j.mu.Lock()
	defer j.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine may have refreshed).
	if j.cachedToken != "" && time.Now().Before(j.tokenExpiry.Add(-tokenSafetyMargin)) {
		return j.cachedToken, nil
	}

	// Resolve API key.
	apiKey := j.APIKey
	if apiKey == "" {
		apiKey = os.Getenv(EnvAPIKey)
	}
	if apiKey == "" {
		return "", &APIError{
			Message: "no API key provided: set APIKey field or SPEECHMATICS_API_KEY environment variable",
		}
	}

	// Resolve management platform URL.
	mgmtURL := j.ManagementPlatformURL
	if mgmtURL == "" {
		mgmtURL = DefaultManagementPlatformURL
	}

	// Use default HTTP client if none configured.
	client := j.httpClient
	if client == nil {
		client = http.DefaultClient
		j.httpClient = client
	}

	// Build request body.
	reqBody := jwtRequest{TTL: j.TTL}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", &APIError{
			Message: "failed to marshal JWT request body",
			Err:     err,
		}
	}

	// Build HTTP request.
	url := fmt.Sprintf("%s/v1/api_keys?type=%s", mgmtURL, j.Type)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", &APIError{
			Message: "failed to create JWT request",
			Err:     err,
		}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// Execute request.
	resp, err := client.Do(req)
	if err != nil {
		return "", &APIError{
			Message: "JWT token exchange request failed",
			Err:     err,
		}
	}
	defer func() { _ = resp.Body.Close() }()

	// Read response body.
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", &APIError{
			StatusCode: resp.StatusCode,
			Message:    "failed to read JWT response body",
			Err:        err,
		}
	}

	// Check for non-2xx status codes.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &APIError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("JWT token exchange failed: %s", string(respBody)),
		}
	}

	// Parse response.
	var jwtResp jwtResponse
	if err := json.Unmarshal(respBody, &jwtResp); err != nil {
		return "", &APIError{
			StatusCode: resp.StatusCode,
			Message:    "failed to parse JWT response",
			Err:        err,
		}
	}

	if jwtResp.KeyValue == "" {
		return "", &APIError{
			StatusCode: resp.StatusCode,
			Message:    "JWT response contained empty key_value",
		}
	}

	// Cache the token.
	j.cachedToken = jwtResp.KeyValue
	j.tokenExpiry = time.Now().Add(time.Duration(j.TTL) * time.Second)

	return j.cachedToken, nil
}
