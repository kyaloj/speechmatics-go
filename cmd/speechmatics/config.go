package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jsgoecke/speechmatics-go/client"
	"gopkg.in/yaml.v3"
)

// Config holds CLI configuration values loaded from a YAML config file.
// Fields are populated from the config file and may be overridden by
// command-line flags or environment variables.
type Config struct {
	// APIKey is the Speechmatics API key for authentication.
	APIKey string `yaml:"api_key"`

	// BatchURL is the base URL for the batch transcription API.
	BatchURL string `yaml:"batch_url"`

	// RealtimeURL is the base URL for the real-time WebSocket API.
	RealtimeURL string `yaml:"realtime_url"`

	// ManagementPlatformURL is the base URL for JWT token generation.
	ManagementPlatformURL string `yaml:"management_platform_url"`

	// AuthMode is the authentication mode: "apikey" or "jwt".
	AuthMode string `yaml:"auth_mode"`

	// JWTTTL is the requested JWT token time-to-live in seconds.
	JWTTTL int `yaml:"jwt_ttl"`

	// Language is the default transcription language code.
	Language string `yaml:"language"`

	// OperatingPoint is the default operating point: "standard" or "enhanced".
	OperatingPoint string `yaml:"operating_point"`

	// Output is the default output format: "text" or "json".
	Output string `yaml:"output"`
}

// loadConfig reads and parses a YAML configuration file from the given path.
// If path is empty, it defaults to ~/.speechmatics/config.yaml. If the file
// does not exist, an empty Config is returned without error. If the file
// exists but contains invalid YAML, an error is returned.
func loadConfig(path string) (*Config, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return &Config{}, nil
		}
		path = filepath.Join(home, ".speechmatics", "config.yaml")
	}

	data, err := os.ReadFile(path) // #nosec G304 -- config file path from user-provided CLI flag //nolint:gosec
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	return &cfg, nil
}

// resolveString returns the first non-empty value from the following sources,
// in priority order: the command-line flag value, the environment variable,
// the config file value, or the default value.
func resolveString(flag, envVar string, configVal, defaultVal string) string {
	if flag != "" {
		return flag
	}
	if v := os.Getenv(envVar); v != "" {
		return v
	}
	if configVal != "" {
		return configVal
	}
	return defaultVal
}

// resolveAuth builds a ConnectionSettings and AuthProvider from the merged
// configuration sources (flags, environment variables, config file). It
// returns an error if no API key is available from any source.
func resolveAuth(cfg *Config) (client.ConnectionSettings, client.AuthProvider, error) {
	if flagAppliance {
		batchURL := resolveString(flagBatchURL, "SPEECHMATICS_BATCH_URL", cfg.BatchURL, "")
		rtURL := resolveString(flagRTURL, "SPEECHMATICS_RT_URL", cfg.RealtimeURL, "")
		settings := client.ConnectionSettings{
			BatchURL:    batchURL,
			RealtimeURL: rtURL,
		}
		settings.Resolve()
		return settings, &client.NoAuth{}, nil
	}

	apiKey := resolveString(flagAPIKey, "SPEECHMATICS_API_KEY", cfg.APIKey, "")
	batchURL := resolveString(flagBatchURL, "SPEECHMATICS_BATCH_URL", cfg.BatchURL, "")
	rtURL := resolveString(flagRTURL, "SPEECHMATICS_RT_URL", cfg.RealtimeURL, "")
	mgmtURL := resolveString("", "", cfg.ManagementPlatformURL, "")

	settings := client.ConnectionSettings{
		APIKey:                apiKey,
		BatchURL:              batchURL,
		RealtimeURL:           rtURL,
		ManagementPlatformURL: mgmtURL,
	}
	settings.Resolve()

	if apiKey == "" {
		return settings, nil, fmt.Errorf("no API key provided: use --api-key flag, SPEECHMATICS_API_KEY env var, or config file")
	}

	authMode := resolveString(flagAuthMode, "", cfg.AuthMode, "apikey")

	var auth client.AuthProvider
	if authMode == "jwt" {
		ttl := flagJWTTTL
		if ttl == 0 {
			ttl = cfg.JWTTTL
		}
		jwtType := resolveString(flagJWTType, "", "", "batch")
		auth = &client.JWTAuth{
			APIKey:                apiKey,
			ManagementPlatformURL: settings.ManagementPlatformURL,
			TTL:                   ttl,
			Type:                  jwtType,
		}
	} else {
		auth = &client.APIKeyAuth{
			APIKey: apiKey,
		}
	}

	return settings, auth, nil
}
