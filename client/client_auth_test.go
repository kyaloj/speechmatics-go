package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jsgoecke/speechmatics-go/models"
)

// setupMockServer creates a mock HTTP server for testing
func setupMockServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	// Create a test server
	server := httptest.NewServer(handler)

	// Create a client using the test server URL
	config := models.ConnectionSettings{
		BaseURL:               server.URL,
		AuthURL:               server.URL + "/auth/token",
		APIKey:                "test-api-key",
		TokenRefreshThreshold: 5 * time.Minute,
	}
	client := NewClient(config)

	// Use a custom HTTP client with the test server URL
	client.httpClient = server.Client()

	return server, client
}

// TestAuthTokenRequest tests the token request process
func TestAuthTokenRequest(t *testing.T) {
	// Create a mock server that returns a valid token
	server, client := setupMockServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if this is a token request
		if r.URL.Path == "/auth/token" {
			// Check if the API key is in the Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader != "Basic test-api-key" {
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte("Invalid API key"))
				return
			}

			// Return a valid token
			token := models.AuthToken{
				Token:     "test-token",
				ExpiresAt: time.Now().Add(1 * time.Hour),
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(token)
			return
		}

		// For other requests, check if the Bearer token is set
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid token"))
			return
		}

		// Return a successful response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "success"}`))
	}))
	defer server.Close()

	// Test getting a token
	ctx := context.Background()
	err := client.ensureValidToken(ctx)
	if err != nil {
		t.Errorf("Failed to get token: %v", err)
	}

	// Check if the token is stored correctly
	if client.token == nil {
		t.Error("Token is nil")
	} else if client.token.Token != "test-token" {
		t.Errorf("Wrong token value: got %s, want %s", client.token.Token, "test-token")
	}

	// Test making an authenticated request using the helper
	resp, err := client.makeAuthenticatedRequest(ctx, "GET", "/some/endpoint", nil)
	if err != nil {
		t.Errorf("Failed to make authenticated request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Wrong status code: got %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

// TestAuthTokenRefresh tests the token refresh process
func TestAuthTokenRefresh(t *testing.T) {
	tokenRefreshCount := 0

	// Create a mock server that simulates token expiration and refresh
	server, client := setupMockServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" {
			tokenRefreshCount++

			// Return a valid token
			token := models.AuthToken{
				Token:     "test-token-" + time.Now().Format(time.RFC3339),
				ExpiresAt: time.Now().Add(1 * time.Hour),
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(token)
			return
		}

		// For other endpoints, just return success
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx := context.Background()

	// Get initial token
	err := client.ensureValidToken(ctx)
	if err != nil {
		t.Errorf("Failed to get initial token: %v", err)
	}

	initialToken := client.token.Token

	// Force token expiration
	// Force token expiration - set it far enough in the past to exceed the refresh threshold
	client.token.ExpiresAt = time.Now().Add(-10 * time.Minute)

	// Try to ensure valid token again, should trigger a refresh
	err = client.ensureValidToken(ctx)
	if err != nil {
		t.Errorf("Failed to refresh token: %v", err)
	}

	// Verify the token was refreshed
	if client.token.Token == initialToken {
		t.Error("Token was not refreshed")
	}

	if tokenRefreshCount != 2 {
		t.Errorf("Expected 2 token requests, got %d", tokenRefreshCount)
	}
}

// TestAuthError tests handling of authentication errors
func TestAuthError(t *testing.T) {
	// Create a mock server that returns auth errors
	server, client := setupMockServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always return 401 Unauthorized
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Invalid API key"))
	}))
	defer server.Close()

	// Try to get a token with an invalid API key
	ctx := context.Background()
	err := client.ensureValidToken(ctx)

	// Check if the error is of type AuthError
	authErr, ok := err.(*AuthError)
	if !ok {
		t.Errorf("Expected AuthError, got %T", err)
	} else {
		if authErr.Code != http.StatusUnauthorized {
			t.Errorf("Wrong error code: got %d, want %d", authErr.Code, http.StatusUnauthorized)
		}
	}

	// The token should be nil since the request failed
	if client.token != nil {
		t.Error("Token should be nil after auth error")
	}
}

// TestTokenCaching tests that tokens are cached and reused
func TestTokenCaching(t *testing.T) {
	tokenRequestCount := 0

	// Create a mock server that counts token requests
	server, client := setupMockServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" {
			tokenRequestCount++

			// Return a valid token with long expiration
			token := models.AuthToken{
				Token:     "test-token",
				ExpiresAt: time.Now().Add(1 * time.Hour),
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(token)
			return
		}

		// For other endpoints, just return success
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx := context.Background()

	// First token request
	err := client.ensureValidToken(ctx)
	if err != nil {
		t.Errorf("Failed to get token: %v", err)
	}

	// Second token request should use cached token
	err = client.ensureValidToken(ctx)
	if err != nil {
		t.Errorf("Failed to use cached token: %v", err)
	}

	// Should only have 1 token request since the second used the cache
	if tokenRequestCount != 1 {
		t.Errorf("Expected 1 token request, got %d", tokenRequestCount)
	}
}
