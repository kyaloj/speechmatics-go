package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConnectionSettings_Resolve_ExplicitValues(t *testing.T) {
	cs := ConnectionSettings{
		BatchURL:              "https://custom-batch.example.com",
		RealtimeURL:           "wss://custom-rt.example.com",
		APIKey:                "explicit-key",
		ManagementPlatformURL: "https://custom-mgmt.example.com",
	}

	// Set env vars to ensure explicit values take priority.
	t.Setenv(EnvBatchURL, "https://env-batch.example.com")
	t.Setenv(EnvRTURL, "wss://env-rt.example.com")
	t.Setenv(EnvAPIKey, "env-key")

	cs.Resolve()

	if cs.BatchURL != "https://custom-batch.example.com" {
		t.Errorf("BatchURL: expected explicit value, got %q", cs.BatchURL)
	}
	if cs.RealtimeURL != "wss://custom-rt.example.com" {
		t.Errorf("RealtimeURL: expected explicit value, got %q", cs.RealtimeURL)
	}
	if cs.APIKey != "explicit-key" {
		t.Errorf("APIKey: expected explicit value, got %q", cs.APIKey)
	}
	if cs.ManagementPlatformURL != "https://custom-mgmt.example.com" {
		t.Errorf("ManagementPlatformURL: expected explicit value, got %q", cs.ManagementPlatformURL)
	}
}

func TestConnectionSettings_Resolve_EnvVarFallback(t *testing.T) {
	t.Setenv(EnvBatchURL, "https://env-batch.example.com")
	t.Setenv(EnvRTURL, "wss://env-rt.example.com")
	t.Setenv(EnvAPIKey, "env-api-key-12345")

	cs := ConnectionSettings{}
	cs.Resolve()

	if cs.BatchURL != "https://env-batch.example.com" {
		t.Errorf("BatchURL: expected env var value, got %q", cs.BatchURL)
	}
	if cs.RealtimeURL != "wss://env-rt.example.com" {
		t.Errorf("RealtimeURL: expected env var value, got %q", cs.RealtimeURL)
	}
	if cs.APIKey != "env-api-key-12345" {
		t.Errorf("APIKey: expected env var value, got %q", cs.APIKey)
	}
	if cs.ManagementPlatformURL != DefaultManagementPlatformURL {
		t.Errorf("ManagementPlatformURL: expected default %q, got %q",
			DefaultManagementPlatformURL, cs.ManagementPlatformURL)
	}
}

func TestConnectionSettings_Resolve_Defaults(t *testing.T) {
	// Ensure env vars are unset so defaults apply.
	t.Setenv(EnvBatchURL, "")
	t.Setenv(EnvRTURL, "")
	t.Setenv(EnvAPIKey, "")

	cs := ConnectionSettings{}
	cs.Resolve()

	if cs.BatchURL != DefaultBatchURL {
		t.Errorf("BatchURL: expected default %q, got %q", DefaultBatchURL, cs.BatchURL)
	}
	if cs.RealtimeURL != DefaultRealtimeURL {
		t.Errorf("RealtimeURL: expected default %q, got %q", DefaultRealtimeURL, cs.RealtimeURL)
	}
	if cs.APIKey != "" {
		t.Errorf("APIKey: expected empty string when no env var set, got %q", cs.APIKey)
	}
	if cs.ManagementPlatformURL != DefaultManagementPlatformURL {
		t.Errorf("ManagementPlatformURL: expected default %q, got %q",
			DefaultManagementPlatformURL, cs.ManagementPlatformURL)
	}
}

func TestNoAuth_GetToken(t *testing.T) {
	auth := &NoAuth{}
	token, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "" {
		t.Errorf("expected empty token, got %q", token)
	}
}

func TestAPIKeyAuth_ExplicitKey(t *testing.T) {
	auth := &APIKeyAuth{APIKey: "my-secret-key"}
	token, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "my-secret-key" {
		t.Errorf("expected %q, got %q", "my-secret-key", token)
	}
}

func TestAPIKeyAuth_EnvVarFallback(t *testing.T) {
	t.Setenv(EnvAPIKey, "env-secret-key")

	auth := &APIKeyAuth{} // No explicit key.
	token, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "env-secret-key" {
		t.Errorf("expected %q, got %q", "env-secret-key", token)
	}
}

func TestAPIKeyAuth_NoKeyError(t *testing.T) {
	// Ensure env var is unset.
	t.Setenv(EnvAPIKey, "")

	auth := &APIKeyAuth{}
	_, err := auth.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected error when no API key available, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 0 {
		t.Errorf("expected StatusCode 0 for missing key error, got %d", apiErr.StatusCode)
	}
}

func TestJWTAuth_TokenExchange(t *testing.T) {
	var (
		receivedMethod string
		receivedAuth   string
		receivedBody   jwtRequest
		receivedPath   string
		receivedQuery  string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		receivedAuth = r.Header.Get("Authorization")
		receivedPath = r.URL.Path
		receivedQuery = r.URL.RawQuery

		if err := json.NewDecoder(r.Body).Decode(&receivedBody); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		resp := jwtResponse{KeyValue: "jwt-token-abc123"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	auth := &JWTAuth{
		APIKey:                "my-api-key",
		ManagementPlatformURL: server.URL,
		TTL:                   60,
		Type:                  "batch",
		httpClient:            server.Client(),
	}

	token, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token != "jwt-token-abc123" {
		t.Errorf("expected token %q, got %q", "jwt-token-abc123", token)
	}
	if receivedMethod != http.MethodPost {
		t.Errorf("expected POST method, got %q", receivedMethod)
	}
	if receivedAuth != "Bearer my-api-key" {
		t.Errorf("expected Authorization header %q, got %q", "Bearer my-api-key", receivedAuth)
	}
	if receivedPath != "/v1/api_keys" {
		t.Errorf("expected path %q, got %q", "/v1/api_keys", receivedPath)
	}
	if receivedQuery != "type=batch" {
		t.Errorf("expected query %q, got %q", "type=batch", receivedQuery)
	}
	if receivedBody.TTL != 60 {
		t.Errorf("expected TTL 60 in request body, got %d", receivedBody.TTL)
	}
}

func TestJWTAuth_TokenCaching(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		resp := jwtResponse{KeyValue: fmt.Sprintf("token-%d", requestCount.Load())}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	auth := &JWTAuth{
		APIKey:                "test-key",
		ManagementPlatformURL: server.URL,
		TTL:                   3600, // 1 hour, well beyond safety margin.
		Type:                  "batch",
		httpClient:            server.Client(),
	}

	// First call should hit the server.
	token1, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("first call: unexpected error: %v", err)
	}

	// Second call should use cache, not hit the server.
	token2, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("second call: unexpected error: %v", err)
	}

	if token1 != token2 {
		t.Errorf("expected cached token %q, got %q", token1, token2)
	}
	if count := requestCount.Load(); count != 1 {
		t.Errorf("expected 1 HTTP request (cached), got %d", count)
	}
}

func TestJWTAuth_TokenRefresh(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		resp := jwtResponse{KeyValue: fmt.Sprintf("token-%d", count)}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	auth := &JWTAuth{
		APIKey:                "test-key",
		ManagementPlatformURL: server.URL,
		TTL:                   60,
		Type:                  "rt",
		httpClient:            server.Client(),
	}

	// First call gets a token.
	token1, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("first call: unexpected error: %v", err)
	}
	if token1 != "token-1" {
		t.Errorf("expected %q, got %q", "token-1", token1)
	}

	// Simulate token expiry by setting expiry to the past.
	auth.mu.Lock()
	auth.tokenExpiry = time.Now().Add(-1 * time.Minute)
	auth.mu.Unlock()

	// Second call should detect expired token and fetch a new one.
	token2, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("second call: unexpected error: %v", err)
	}
	if token2 != "token-2" {
		t.Errorf("expected %q, got %q", "token-2", token2)
	}

	if count := requestCount.Load(); count != 2 {
		t.Errorf("expected 2 HTTP requests after expiry, got %d", count)
	}
}

func TestJWTAuth_ConcurrentAccess(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		// Small delay to increase chance of concurrent access.
		time.Sleep(10 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		resp := jwtResponse{KeyValue: "concurrent-token"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	auth := &JWTAuth{
		APIKey:                "test-key",
		ManagementPlatformURL: server.URL,
		TTL:                   3600,
		Type:                  "batch",
		httpClient:            server.Client(),
	}

	const goroutines = 20
	var wg sync.WaitGroup
	wg.Add(goroutines)

	errs := make([]error, goroutines)
	tokens := make([]string, goroutines)

	for i := 0; i < goroutines; i++ {
		go func(idx int) {
			defer wg.Done()
			token, err := auth.GetToken(context.Background())
			errs[idx] = err
			tokens[idx] = token
		}(i)
	}

	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("goroutine %d: unexpected error: %v", i, err)
		}
	}

	for i, token := range tokens {
		if token != "concurrent-token" {
			t.Errorf("goroutine %d: expected %q, got %q", i, "concurrent-token", token)
		}
	}

	// Due to the double-check pattern, we expect only 1 actual HTTP request
	// (or a small number if goroutines race on the first check).
	if count := requestCount.Load(); count > 3 {
		t.Errorf("expected at most 3 HTTP requests with concurrent access, got %d", count)
	}
}

func TestJWTAuth_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error": "invalid_api_key", "message": "The API key is not valid"}`)
	}))
	defer server.Close()

	auth := &JWTAuth{
		APIKey:                "bad-key",
		ManagementPlatformURL: server.URL,
		TTL:                   60,
		Type:                  "batch",
		httpClient:            server.Client(),
	}

	_, err := auth.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected error for 401 response, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected StatusCode %d, got %d", http.StatusUnauthorized, apiErr.StatusCode)
	}
}

func TestJWTAuth_DefaultManagementURL(t *testing.T) {
	auth := &JWTAuth{
		APIKey: "test-key",
		TTL:    60,
		Type:   "batch",
	}

	// We cannot actually hit the default URL, but we can verify the field
	// defaults correctly in the GetToken flow by checking that an attempt
	// is made to the default URL. We use a custom HTTP client that intercepts
	// the request.
	var capturedURL string
	auth.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			capturedURL = req.URL.String()
			// Return a valid response so GetToken doesn't error on the HTTP call itself.
			body := `{"key_value": "test-jwt"}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}

	token, err := auth.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "test-jwt" {
		t.Errorf("expected token %q, got %q", "test-jwt", token)
	}

	expectedURL := DefaultManagementPlatformURL + "/v1/api_keys?type=batch"
	if capturedURL != expectedURL {
		t.Errorf("expected URL %q, got %q", expectedURL, capturedURL)
	}
}

// roundTripFunc allows using a function as an http.RoundTripper for test mocking.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
