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

// --- Integration tests below ---

// saveAndClearFlags saves all global flag values, clears them, and returns
// a restore function that must be deferred by the caller.
func saveAndClearFlags() func() {
	saved := struct {
		apiKey    string
		batchURL  string
		rtURL     string
		authMode  string
		jwtTTL    int
		jwtType   string
		config    string
		output    string
		quiet     bool
		verbose   bool
		appliance bool
	}{
		apiKey:    flagAPIKey,
		batchURL:  flagBatchURL,
		rtURL:     flagRTURL,
		authMode:  flagAuthMode,
		jwtTTL:    flagJWTTTL,
		jwtType:   flagJWTType,
		config:    flagConfig,
		output:    flagOutput,
		quiet:     flagQuiet,
		verbose:   flagVerbose,
		appliance: flagAppliance,
	}

	flagAPIKey = ""
	flagBatchURL = ""
	flagRTURL = ""
	flagAuthMode = ""
	flagJWTTTL = 0
	flagJWTType = ""
	flagConfig = ""
	flagOutput = ""
	flagQuiet = false
	flagVerbose = false
	flagAppliance = false

	return func() {
		flagAPIKey = saved.apiKey
		flagBatchURL = saved.batchURL
		flagRTURL = saved.rtURL
		flagAuthMode = saved.authMode
		flagJWTTTL = saved.jwtTTL
		flagJWTType = saved.jwtType
		flagConfig = saved.config
		flagOutput = saved.output
		flagQuiet = saved.quiet
		flagVerbose = saved.verbose
		flagAppliance = saved.appliance
	}
}

// writeConfigFile creates a temporary YAML config file and returns its path.
func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return path
}

func TestConfigIntegration_ConfigValuesUsed(t *testing.T) {
	// When flags and env vars are absent, config file values should be used.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	cfgPath := writeConfigFile(t, `api_key: config-api-key
batch_url: https://config-batch.example.com
realtime_url: wss://config-rt.example.com
management_platform_url: https://config-mgmt.example.com
`)

	flagConfig = cfgPath
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}

	if settings.APIKey != "config-api-key" {
		t.Errorf("APIKey: expected %q, got %q", "config-api-key", settings.APIKey)
	}
	if settings.BatchURL != "https://config-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://config-batch.example.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://config-rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://config-rt.example.com", settings.RealtimeURL)
	}
	if settings.ManagementPlatformURL != "https://config-mgmt.example.com" {
		t.Errorf("ManagementPlatformURL: expected %q, got %q", "https://config-mgmt.example.com", settings.ManagementPlatformURL)
	}

	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "config-api-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "config-api-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_FlagOverridesConfig(t *testing.T) {
	// Flag values should take precedence over config file values.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	cfgPath := writeConfigFile(t, `api_key: config-key
batch_url: https://config-batch.example.com
realtime_url: wss://config-rt.example.com
`)

	flagConfig = cfgPath
	flagAPIKey = "flag-key"
	flagBatchURL = "https://flag-batch.example.com"
	flagRTURL = "wss://flag-rt.example.com"

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}

	if settings.APIKey != "flag-key" {
		t.Errorf("APIKey: expected %q, got %q", "flag-key", settings.APIKey)
	}
	if settings.BatchURL != "https://flag-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://flag-batch.example.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://flag-rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://flag-rt.example.com", settings.RealtimeURL)
	}

	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "flag-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "flag-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_EnvOverridesConfig(t *testing.T) {
	// Env vars should override config file values when flags are absent.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "env-key")
	t.Setenv("SPEECHMATICS_BATCH_URL", "https://env-batch.example.com")
	t.Setenv("SPEECHMATICS_RT_URL", "wss://env-rt.example.com")

	cfgPath := writeConfigFile(t, `api_key: config-key
batch_url: https://config-batch.example.com
realtime_url: wss://config-rt.example.com
`)

	flagConfig = cfgPath

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}

	if settings.APIKey != "env-key" {
		t.Errorf("APIKey: expected %q, got %q", "env-key", settings.APIKey)
	}
	// Note: batch_url and realtime_url env vars are resolved both in resolveAuth
	// (via resolveString) and in settings.Resolve(). Since resolveString picks up
	// the env var, the value passed to ConnectionSettings is the env value, so
	// settings.Resolve() does not overwrite it.
	if settings.BatchURL != "https://env-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://env-batch.example.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://env-rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://env-rt.example.com", settings.RealtimeURL)
	}

	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "env-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "env-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_FlagOverridesEnv(t *testing.T) {
	// Flag values should take precedence over env vars.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "env-key")
	t.Setenv("SPEECHMATICS_BATCH_URL", "https://env-batch.example.com")
	t.Setenv("SPEECHMATICS_RT_URL", "wss://env-rt.example.com")

	cfgPath := writeConfigFile(t, `api_key: config-key
batch_url: https://config-batch.example.com
`)

	flagConfig = cfgPath
	flagAPIKey = "flag-key"
	flagBatchURL = "https://flag-batch.example.com"
	flagRTURL = "wss://flag-rt.example.com"

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}

	if settings.APIKey != "flag-key" {
		t.Errorf("APIKey: expected %q, got %q", "flag-key", settings.APIKey)
	}
	if settings.BatchURL != "https://flag-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://flag-batch.example.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://flag-rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://flag-rt.example.com", settings.RealtimeURL)
	}

	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "flag-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "flag-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_AllFieldsPopulated(t *testing.T) {
	// Verify that all config fields are loaded correctly from the YAML file.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	cfgPath := writeConfigFile(t, `api_key: all-fields-key
batch_url: https://all-batch.example.com
realtime_url: wss://all-rt.example.com
management_platform_url: https://all-mgmt.example.com
auth_mode: apikey
jwt_ttl: 900
language: de
operating_point: enhanced
output: json
`)

	flagConfig = cfgPath
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	// Verify every field was populated from the config file.
	if cfg.APIKey != "all-fields-key" {
		t.Errorf("APIKey: expected %q, got %q", "all-fields-key", cfg.APIKey)
	}
	if cfg.BatchURL != "https://all-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://all-batch.example.com", cfg.BatchURL)
	}
	if cfg.RealtimeURL != "wss://all-rt.example.com" {
		t.Errorf("RealtimeURL: expected %q, got %q", "wss://all-rt.example.com", cfg.RealtimeURL)
	}
	if cfg.ManagementPlatformURL != "https://all-mgmt.example.com" {
		t.Errorf("ManagementPlatformURL: expected %q, got %q", "https://all-mgmt.example.com", cfg.ManagementPlatformURL)
	}
	if cfg.AuthMode != "apikey" {
		t.Errorf("AuthMode: expected %q, got %q", "apikey", cfg.AuthMode)
	}
	if cfg.JWTTTL != 900 {
		t.Errorf("JWTTTL: expected %d, got %d", 900, cfg.JWTTTL)
	}
	if cfg.Language != "de" {
		t.Errorf("Language: expected %q, got %q", "de", cfg.Language)
	}
	if cfg.OperatingPoint != "enhanced" {
		t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", cfg.OperatingPoint)
	}
	if cfg.Output != "json" {
		t.Errorf("Output: expected %q, got %q", "json", cfg.Output)
	}

	// Also verify resolveAuth works with all fields.
	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}
	if settings.APIKey != "all-fields-key" {
		t.Errorf("settings.APIKey: expected %q, got %q", "all-fields-key", settings.APIKey)
	}
	if settings.BatchURL != "https://all-batch.example.com" {
		t.Errorf("settings.BatchURL: expected %q, got %q", "https://all-batch.example.com", settings.BatchURL)
	}
	if settings.RealtimeURL != "wss://all-rt.example.com" {
		t.Errorf("settings.RealtimeURL: expected %q, got %q", "wss://all-rt.example.com", settings.RealtimeURL)
	}
	if settings.ManagementPlatformURL != "https://all-mgmt.example.com" {
		t.Errorf("settings.ManagementPlatformURL: expected %q, got %q", "https://all-mgmt.example.com", settings.ManagementPlatformURL)
	}

	// auth_mode=apikey should produce APIKeyAuth.
	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "all-fields-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "all-fields-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_JWTAuthFromConfig(t *testing.T) {
	// Verify that auth_mode=jwt in config produces JWTAuth with correct TTL.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	cfgPath := writeConfigFile(t, `api_key: jwt-config-key
auth_mode: jwt
jwt_ttl: 120
management_platform_url: https://jwt-mgmt.example.com
`)

	flagConfig = cfgPath
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}

	if settings.APIKey != "jwt-config-key" {
		t.Errorf("APIKey: expected %q, got %q", "jwt-config-key", settings.APIKey)
	}
	if settings.ManagementPlatformURL != "https://jwt-mgmt.example.com" {
		t.Errorf("ManagementPlatformURL: expected %q, got %q", "https://jwt-mgmt.example.com", settings.ManagementPlatformURL)
	}

	jwtAuth, ok := auth.(*client.JWTAuth)
	if !ok {
		t.Fatalf("expected *client.JWTAuth, got %T", auth)
	}
	if jwtAuth.APIKey != "jwt-config-key" {
		t.Errorf("JWTAuth.APIKey: expected %q, got %q", "jwt-config-key", jwtAuth.APIKey)
	}
	if jwtAuth.TTL != 120 {
		t.Errorf("JWTAuth.TTL: expected %d, got %d", 120, jwtAuth.TTL)
	}
	if jwtAuth.ManagementPlatformURL != "https://jwt-mgmt.example.com" {
		t.Errorf("JWTAuth.ManagementPlatformURL: expected %q, got %q", "https://jwt-mgmt.example.com", jwtAuth.ManagementPlatformURL)
	}
	// When flagJWTType is empty, resolveString returns "batch" as default.
	if jwtAuth.Type != "batch" {
		t.Errorf("JWTAuth.Type: expected %q, got %q", "batch", jwtAuth.Type)
	}
}

func TestConfigIntegration_CustomConfigPath(t *testing.T) {
	// Verify that a non-default config path is loaded correctly.
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// Create a config file in a deeply nested custom directory.
	dir := t.TempDir()
	customDir := filepath.Join(dir, "custom", "nested", "deeply")
	if err := os.MkdirAll(customDir, 0755); err != nil {
		t.Fatalf("failed to create nested dir: %v", err)
	}
	customPath := filepath.Join(customDir, "my-speechmatics.yaml")
	content := `api_key: custom-path-key
batch_url: https://custom-batch.example.com
language: fr
operating_point: standard
`
	if err := os.WriteFile(customPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write custom config: %v", err)
	}

	flagConfig = customPath
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	if cfg.APIKey != "custom-path-key" {
		t.Errorf("APIKey: expected %q, got %q", "custom-path-key", cfg.APIKey)
	}
	if cfg.BatchURL != "https://custom-batch.example.com" {
		t.Errorf("BatchURL: expected %q, got %q", "https://custom-batch.example.com", cfg.BatchURL)
	}
	if cfg.Language != "fr" {
		t.Errorf("Language: expected %q, got %q", "fr", cfg.Language)
	}
	if cfg.OperatingPoint != "standard" {
		t.Errorf("OperatingPoint: expected %q, got %q", "standard", cfg.OperatingPoint)
	}

	// Also verify resolveAuth works with the custom-path config.
	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth failed: %v", err)
	}
	if settings.APIKey != "custom-path-key" {
		t.Errorf("settings.APIKey: expected %q, got %q", "custom-path-key", settings.APIKey)
	}
	if settings.BatchURL != "https://custom-batch.example.com" {
		t.Errorf("settings.BatchURL: expected %q, got %q", "https://custom-batch.example.com", settings.BatchURL)
	}

	apiKeyAuth, ok := auth.(*client.APIKeyAuth)
	if !ok {
		t.Fatalf("expected *client.APIKeyAuth, got %T", auth)
	}
	if apiKeyAuth.APIKey != "custom-path-key" {
		t.Errorf("APIKeyAuth.APIKey: expected %q, got %q", "custom-path-key", apiKeyAuth.APIKey)
	}
}

func TestConfigIntegration_FullPrecedenceChain(t *testing.T) {
	// Verify the full precedence chain: flag > env > config > default.
	// This test exercises all four levels in a single test to ensure they
	// interact correctly end-to-end.
	restore := saveAndClearFlags()
	defer restore()

	cfgPath := writeConfigFile(t, `api_key: config-key
batch_url: https://config-batch.example.com
realtime_url: wss://config-rt.example.com
`)

	flagConfig = cfgPath
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	// Sub-test 1: Only config values present (default fills remaining).
	t.Run("config only (no flag, no env)", func(t *testing.T) {
		t.Setenv("SPEECHMATICS_API_KEY", "")
		t.Setenv("SPEECHMATICS_BATCH_URL", "")
		t.Setenv("SPEECHMATICS_RT_URL", "")
		flagAPIKey = ""
		flagBatchURL = ""
		flagRTURL = ""

		settings, _, err := resolveAuth(cfg)
		if err != nil {
			t.Fatalf("resolveAuth failed: %v", err)
		}
		if settings.APIKey != "config-key" {
			t.Errorf("APIKey: expected %q, got %q", "config-key", settings.APIKey)
		}
		if settings.BatchURL != "https://config-batch.example.com" {
			t.Errorf("BatchURL: expected %q, got %q", "https://config-batch.example.com", settings.BatchURL)
		}
	})

	// Sub-test 2: Env overrides config.
	t.Run("env overrides config", func(t *testing.T) {
		t.Setenv("SPEECHMATICS_API_KEY", "env-key")
		t.Setenv("SPEECHMATICS_BATCH_URL", "https://env-batch.example.com")
		t.Setenv("SPEECHMATICS_RT_URL", "")
		flagAPIKey = ""
		flagBatchURL = ""
		flagRTURL = ""

		settings, _, err := resolveAuth(cfg)
		if err != nil {
			t.Fatalf("resolveAuth failed: %v", err)
		}
		if settings.APIKey != "env-key" {
			t.Errorf("APIKey: expected %q, got %q", "env-key", settings.APIKey)
		}
		if settings.BatchURL != "https://env-batch.example.com" {
			t.Errorf("BatchURL: expected %q, got %q", "https://env-batch.example.com", settings.BatchURL)
		}
		// RT URL not set via env, so should fall back to config value.
		if settings.RealtimeURL != "wss://config-rt.example.com" {
			t.Errorf("RealtimeURL: expected %q, got %q", "wss://config-rt.example.com", settings.RealtimeURL)
		}
	})

	// Sub-test 3: Flag overrides env and config.
	t.Run("flag overrides env and config", func(t *testing.T) {
		t.Setenv("SPEECHMATICS_API_KEY", "env-key")
		t.Setenv("SPEECHMATICS_BATCH_URL", "https://env-batch.example.com")
		t.Setenv("SPEECHMATICS_RT_URL", "wss://env-rt.example.com")
		flagAPIKey = "flag-key"
		flagBatchURL = "https://flag-batch.example.com"
		flagRTURL = "wss://flag-rt.example.com"

		settings, _, err := resolveAuth(cfg)
		if err != nil {
			t.Fatalf("resolveAuth failed: %v", err)
		}
		if settings.APIKey != "flag-key" {
			t.Errorf("APIKey: expected %q, got %q", "flag-key", settings.APIKey)
		}
		if settings.BatchURL != "https://flag-batch.example.com" {
			t.Errorf("BatchURL: expected %q, got %q", "https://flag-batch.example.com", settings.BatchURL)
		}
		if settings.RealtimeURL != "wss://flag-rt.example.com" {
			t.Errorf("RealtimeURL: expected %q, got %q", "wss://flag-rt.example.com", settings.RealtimeURL)
		}
	})

	// Sub-test 4: Default is used when all sources empty.
	t.Run("default when all empty", func(t *testing.T) {
		t.Setenv("SPEECHMATICS_API_KEY", "just-a-key")
		t.Setenv("SPEECHMATICS_BATCH_URL", "")
		t.Setenv("SPEECHMATICS_RT_URL", "")
		flagAPIKey = ""
		flagBatchURL = ""
		flagRTURL = ""

		emptyCfg := &Config{APIKey: "just-a-key"}
		settings, _, err := resolveAuth(emptyCfg)
		if err != nil {
			t.Fatalf("resolveAuth failed: %v", err)
		}
		// Batch and RT URLs should fall back to defaults via settings.Resolve().
		if settings.BatchURL != client.DefaultBatchURL {
			t.Errorf("BatchURL: expected default %q, got %q", client.DefaultBatchURL, settings.BatchURL)
		}
		if settings.RealtimeURL != client.DefaultRealtimeURL {
			t.Errorf("RealtimeURL: expected default %q, got %q", client.DefaultRealtimeURL, settings.RealtimeURL)
		}
		if settings.ManagementPlatformURL != client.DefaultManagementPlatformURL {
			t.Errorf("ManagementPlatformURL: expected default %q, got %q", client.DefaultManagementPlatformURL, settings.ManagementPlatformURL)
		}
	})
}
