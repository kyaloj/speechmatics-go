package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jsgoecke/speechmatics-go/client"
)

func TestLoadConfig_MissingFile(t *testing.T) {
	cfg, err := loadConfig("/nonexistent/path/to/config.yaml")
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil Config, got nil")
	}
	if cfg.APIKey != "" {
		t.Errorf("expected empty APIKey, got %q", cfg.APIKey)
	}
	if cfg.BatchURL != "" {
		t.Errorf("expected empty BatchURL, got %q", cfg.BatchURL)
	}
	if cfg.AuthMode != "" {
		t.Errorf("expected empty AuthMode, got %q", cfg.AuthMode)
	}
}

func TestLoadConfig_ValidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := []byte(`api_key: test-key-123
batch_url: https://batch.example.com
realtime_url: wss://rt.example.com
management_platform_url: https://mgmt.example.com
auth_mode: jwt
jwt_ttl: 300
language: en
operating_point: enhanced
output: json
`)

	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "test-key-123" {
		t.Errorf("APIKey: expected %q, got %q", "test-key-123", cfg.APIKey)
	}
	if cfg.BatchURL != "https://batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://batch.example.com", cfg.BatchURL)
	}
	if cfg.RealtimeURL != "wss://rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://rt.example.com", cfg.RealtimeURL)
	}
	if cfg.ManagementPlatformURL != "https://mgmt.example.com" {
		t.Errorf("ManagementPlatformURL: expected %q, got %q", "https://mgmt.example.com", cfg.ManagementPlatformURL)
	}
	if cfg.AuthMode != "jwt" {
		t.Errorf("AuthMode: expected %q, got %q", "jwt", cfg.AuthMode)
	}
	if cfg.JWTTTL != 300 {
		t.Errorf("JWTTTL: expected %d, got %d", 300, cfg.JWTTTL)
	}
	if cfg.Language != "en" {
		t.Errorf("Language: expected %q, got %q", "en", cfg.Language)
	}
	if cfg.OperatingPoint != "enhanced" {
		t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", cfg.OperatingPoint)
	}
	if cfg.Output != "json" {
		t.Errorf("Output: expected %q, got %q", "json", cfg.Output)
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := []byte(":::invalid yaml content\n\t\t[[[")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoadConfig_CustomPath(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "custom", "nested")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatalf("failed to create nested dir: %v", err)
	}

	path := filepath.Join(subdir, "my-config.yaml")
	content := []byte(`api_key: custom-path-key
language: fr
operating_point: standard
`)

	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "custom-path-key" {
		t.Errorf("APIKey: expected %q, got %q", "custom-path-key", cfg.APIKey)
	}
	if cfg.Language != "fr" {
		t.Errorf("Language: expected %q, got %q", "fr", cfg.Language)
	}
	if cfg.OperatingPoint != "standard" {
		t.Errorf("OperatingPoint: expected %q, got %q", "standard", cfg.OperatingPoint)
	}
}

func TestResolveString_Precedence(t *testing.T) {
	const envKey = "TEST_RESOLVE_STRING_PRECEDENCE"

	t.Run("flag wins over all", func(t *testing.T) {
		t.Setenv(envKey, "env-value")
		got := resolveString("flag-value", envKey, "config-value", "default-value")
		if got != "flag-value" {
			t.Errorf("expected flag value %q, got %q", "flag-value", got)
		}
	})

	t.Run("env wins when flag empty", func(t *testing.T) {
		t.Setenv(envKey, "env-value")
		got := resolveString("", envKey, "config-value", "default-value")
		if got != "env-value" {
			t.Errorf("expected env value %q, got %q", "env-value", got)
		}
	})

	t.Run("config wins when flag and env empty", func(t *testing.T) {
		t.Setenv(envKey, "")
		got := resolveString("", envKey, "config-value", "default-value")
		if got != "config-value" {
			t.Errorf("expected config value %q, got %q", "config-value", got)
		}
	})

	t.Run("default when all empty", func(t *testing.T) {
		t.Setenv(envKey, "")
		got := resolveString("", envKey, "", "default-value")
		if got != "default-value" {
			t.Errorf("expected default value %q, got %q", "default-value", got)
		}
	})
}

func TestResolveAuth_APIKey(t *testing.T) {
	// Clear env vars so they don't interfere.
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// Save and restore global flag vars.
	oldAPIKey := flagAPIKey
	oldBatchURL := flagBatchURL
	oldRTURL := flagRTURL
	oldAuthMode := flagAuthMode
	oldJWTTTL := flagJWTTTL
	oldJWTType := flagJWTType
	defer func() {
		flagAPIKey = oldAPIKey
		flagBatchURL = oldBatchURL
		flagRTURL = oldRTURL
		flagAuthMode = oldAuthMode
		flagJWTTTL = oldJWTTTL
		flagJWTType = oldJWTType
	}()

	flagAPIKey = "test-api-key"
	flagBatchURL = "https://batch.test.com"
	flagRTURL = "wss://rt.test.com"
	flagAuthMode = ""
	flagJWTTTL = 0
	flagJWTType = ""

	cfg := &Config{}
	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify ConnectionSettings are populated.
	if settings.APIKey != "test-api-key" {
		t.Errorf("APIKey: expected %q, got %q", "test-api-key", settings.APIKey)
	}
	if settings.BatchURL != "https://batch.test.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://batch.test.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://rt.test.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://rt.test.com", settings.RealtimeURL)
	}

	// Default auth mode should create APIKeyAuth.
	if auth == nil {
		t.Fatal("expected non-nil AuthProvider")
	}
	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "test-api-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "test-api-key", apiKeyAuth.APIKey)
	}
}

func TestResolveAuth_JWT(t *testing.T) {
	// Clear env vars so they don't interfere.
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// Save and restore global flag vars.
	oldAPIKey := flagAPIKey
	oldBatchURL := flagBatchURL
	oldRTURL := flagRTURL
	oldAuthMode := flagAuthMode
	oldJWTTTL := flagJWTTTL
	oldJWTType := flagJWTType
	defer func() {
		flagAPIKey = oldAPIKey
		flagBatchURL = oldBatchURL
		flagRTURL = oldRTURL
		flagAuthMode = oldAuthMode
		flagJWTTTL = oldJWTTTL
		flagJWTType = oldJWTType
	}()

	flagAPIKey = "jwt-api-key"
	flagBatchURL = ""
	flagRTURL = ""
	flagAuthMode = "jwt"
	flagJWTTTL = 600
	flagJWTType = "rt"

	cfg := &Config{}
	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the API key was set on settings.
	if settings.APIKey != "jwt-api-key" {
		t.Errorf("APIKey: expected %q, got %q", "jwt-api-key", settings.APIKey)
	}

	// Auth should be JWTAuth.
	if auth == nil {
		t.Fatal("expected non-nil AuthProvider")
	}
	jwtAuth, ok := auth.(*client.JWTAuth)
	if !ok {
		t.Fatalf("expected *client.JWTAuth, got %T", auth)
	}
	if jwtAuth.APIKey != "jwt-api-key" {
		t.Errorf("JWTAuth.APIKey: expected %q, got %q", "jwt-api-key", jwtAuth.APIKey)
	}
	if jwtAuth.TTL != 600 {
		t.Errorf("JWTAuth.TTL: expected %d, got %d", 600, jwtAuth.TTL)
	}
	if jwtAuth.Type != "rt" {
		t.Errorf("JWTAuth.Type: expected %q, got %q", "rt", jwtAuth.Type)
	}
}

func TestResolveAuth_MissingKey(t *testing.T) {
	// Clear env vars so no key is available.
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// Save and restore global flag vars.
	oldAPIKey := flagAPIKey
	oldBatchURL := flagBatchURL
	oldRTURL := flagRTURL
	oldAuthMode := flagAuthMode
	oldJWTTTL := flagJWTTTL
	oldJWTType := flagJWTType
	defer func() {
		flagAPIKey = oldAPIKey
		flagBatchURL = oldBatchURL
		flagRTURL = oldRTURL
		flagAuthMode = oldAuthMode
		flagJWTTTL = oldJWTTTL
		flagJWTType = oldJWTType
	}()

	flagAPIKey = ""
	flagBatchURL = ""
	flagRTURL = ""
	flagAuthMode = ""
	flagJWTTTL = 0
	flagJWTType = ""

	cfg := &Config{}
	_, _, err := resolveAuth(cfg)
	if err == nil {
		t.Fatal("expected error when no API key available, got nil")
	}
}
