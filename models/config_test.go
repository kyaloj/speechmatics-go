package models

import (
	"testing"
	"time"
)

func TestConnectionSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings ConnectionSettings
		want     bool
	}{
		{
			name: "valid connection settings",
			settings: ConnectionSettings{
				BaseURL: "https://asr.api.speechmatics.com/v2",
				APIKey:  "test-key-123",
			},
			want: true,
		},
		{
			name: "empty base URL",
			settings: ConnectionSettings{
				BaseURL: "",
				APIKey:  "test-key-123",
			},
			want: false,
		},
		{
			name: "empty API key",
			settings: ConnectionSettings{
				BaseURL: "https://asr.api.speechmatics.com/v2",
				APIKey:  "",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want {
				if tt.settings.BaseURL == "" || tt.settings.APIKey == "" {
					t.Errorf("Expected valid settings, got invalid: BaseURL=%s, APIKey=%s", tt.settings.BaseURL, tt.settings.APIKey)
				}
			} else {
				if tt.settings.BaseURL != "" && tt.settings.APIKey != "" {
					t.Errorf("Expected invalid settings, got valid: BaseURL=%s, APIKey=%s", tt.settings.BaseURL, tt.settings.APIKey)
				}
			}
		})
	}
}

func TestBatchTranscriptionConfig(t *testing.T) {
	tests := []struct {
		name   string
		config BatchTranscriptionConfig
	}{
		{
			name: "basic config",
			config: BatchTranscriptionConfig{
				Language:            "en",
				DiarizationEnabled:  true,
				PunctuationOverhaul: true,
				AdditionalVocab:     []string{"custom", "words"},
			},
		},
		{
			name: "minimal config",
			config: BatchTranscriptionConfig{
				Language: "es",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Language == "" {
				t.Error("Language should not be empty")
			}
		})
	}
}

func TestRealtimeTranscriptionConfig(t *testing.T) {
	tests := []struct {
		name   string
		config RealtimeTranscriptionConfig
	}{
		{
			name: "full config",
			config: RealtimeTranscriptionConfig{
				Language:        "en",
				EnablePartials:  true,
				MaxDelay:        2.5,
				AdditionalVocab: []string{"AI", "ML", "NLP"},
			},
		},
		{
			name: "basic config",
			config: RealtimeTranscriptionConfig{
				Language: "de",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Language == "" {
				t.Error("Language should not be empty")
			}
		})
	}
}

func TestRealtimeMessage(t *testing.T) {
	metadata := MessageMetadata{
		TransactionID: "test-transaction",
		RequestID:     "test-request",
		AudioFormat:   "pcm_16k",
		Language:      "en",
	}

	message := RealtimeMessage{
		Message:  "StartRecognition",
		Metadata: &metadata,
	}

	if message.Message != "StartRecognition" {
		t.Errorf("Expected message 'StartRecognition', got '%s'", message.Message)
	}

	if message.Metadata.Language != "en" {
		t.Errorf("Expected language 'en', got '%s'", message.Metadata.Language)
	}
}

func TestRealtimeTranscript(t *testing.T) {
	timestamp := time.Now()
	transcript := RealtimeTranscript{
		Transcript: "Hello world",
		Language:   "en",
		Timestamp:  timestamp,
		Confidence: 0.95,
	}

	if transcript.Transcript != "Hello world" {
		t.Errorf("Expected transcript 'Hello world', got '%s'", transcript.Transcript)
	}

	if transcript.Language != "en" {
		t.Errorf("Expected language 'en', got '%s'", transcript.Language)
	}

	if transcript.Confidence < 0.0 || transcript.Confidence > 1.0 {
		t.Errorf("Expected confidence between 0.0 and 1.0, got %f", transcript.Confidence)
	}
}

func TestRealtimeError(t *testing.T) {
	err := RealtimeError{
		Type:    "ConnectionError",
		Message: "Failed to connect to server",
		Code:    "CONNECTION_FAILED",
	}

	if err.Type != "ConnectionError" {
		t.Errorf("Expected error type 'ConnectionError', got '%s'", err.Type)
	}

	if err.Message == "" {
		t.Error("Error message should not be empty")
	}

	if err.Code == "" {
		t.Error("Error code should not be empty")
	}
}
