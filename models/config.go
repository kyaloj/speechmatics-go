// Package models contains data structures for configuring the Speechmatics Go library.
// These models mirror the Python library's configuration options for consistency.
//
// Usage:
//
//	import "github.com/yourusername/speechmatics-go/models"
//
//	// Create connection settings
//	conn := models.ConnectionSettings{
//	    BaseURL: "https://asr.api.speechmatics.com/v2",
//	    APIKey:  "your-api-key",
//	}
//
//	// Configure batch transcription
//	config := models.BatchTranscriptionConfig{
//	    Language:           "en",
//	    DiarizationEnabled: true,
//	    AdditionalVocab:    []string{"custom", "words"},
//	}
package models

import "time"

// ConnectionSettings holds the connection details for the Speechmatics API.
// This struct is used to establish authenticated connections to the Speechmatics service.
//
// Fields:
//   - BaseURL: The base URL for the Speechmatics API endpoints
//   - APIKey: Your Speechmatics API key for authentication
//   - AuthURL: The URL for authentication endpoint (defaults to BaseURL + "/auth/token" if empty)
//   - TokenRefreshThreshold: Time before token expiry to attempt refresh (defaults to 5 minutes)
//
// Example:
//
//	settings := ConnectionSettings{
//	    BaseURL: "https://asr.api.speechmatics.com/v2",
//	    APIKey:  "your-api-key-here",
//	}
type ConnectionSettings struct {
	// BaseURL is the base URL for the Speechmatics API (e.g., "https://asr.api.speechmatics.com/v2").
	BaseURL string
	// APIKey is the API key for authentication.
	APIKey string
	// AuthURL is the authentication endpoint URL (optional, derived from BaseURL if empty).
	AuthURL string
	// TokenRefreshThreshold is the duration before token expiry to refresh (defaults to 5 minutes).
	TokenRefreshThreshold time.Duration
}

// AuthToken represents an authentication token from the Speechmatics API.
type AuthToken struct {
	// Token is the Bearer token string.
	Token string `json:"token"`
	// ExpiresAt is the token expiration timestamp.
	ExpiresAt time.Time `json:"expires_at"`
	// IsValid indicates if the token is currently valid.
	IsValid bool `json:"-"`
}

// IsExpired checks if the token is expired or about to expire within the threshold duration.
func (t *AuthToken) IsExpired(threshold time.Duration) bool {
	if t == nil || t.Token == "" || !t.IsValid {
		return true
	}
	return time.Now().Add(threshold).After(t.ExpiresAt)
}

// TranscriptionConfig holds configuration options for the transcription aspect of a job.
// This represents the inner transcription_config object in the Speechmatics API.
//
// Fields:
//   - Language: Language code for transcription (e.g., "en", "es", "fr")
//   - Diarization: Enable speaker diarization to identify different speakers ("speaker" or "")
//   - AdditionalVocab: List of custom vocabulary objects to improve recognition accuracy
//   - EnableEntities: Enable named entity recognition in transcription
//   - OperatingPoint: Accuracy vs speed trade-off ("enhanced", "standard")
type TranscriptionConfig struct {
	// Language specifies the language code for transcription (e.g., "en" for English).
	Language string `json:"language"`
	// Diarization sets the diarization mode ("speaker" to enable, empty string to disable)
	Diarization string `json:"diarization,omitempty"`
	// AdditionalVocab provides custom vocabulary to improve recognition.
	AdditionalVocab []AdditionalVocabItem `json:"additional_vocab,omitempty"`
	// EnableEntities enables named entity recognition in transcription output.
	EnableEntities bool `json:"enable_entities,omitempty"`
	// OperatingPoint sets the accuracy vs speed trade-off.
	// Valid values: "enhanced" (higher accuracy), "standard" (balanced).
	OperatingPoint string `json:"operating_point,omitempty"`
}

// SentimentAnalysisConfig holds configuration options for sentiment analysis.
// This is an empty struct as the API only needs its presence to enable sentiment analysis.
type SentimentAnalysisConfig struct {
	// Currently, Speechmatics API uses an empty object for sentiment_analysis_config
}

// AdditionalVocabItem represents a custom vocabulary item with content.
type AdditionalVocabItem struct {
	// Content is the actual vocabulary word or phrase
	Content string `json:"content"`
}

// BatchTranscriptionConfig holds configuration options for batch transcription jobs.
// Batch transcription processes pre-recorded audio files and provides detailed results.
// This struct matches the API's expected format with nested TranscriptionConfig.
//
// Fields:
//   - Type: The type of job ("transcription" is the standard value)
//   - TranscriptionConfig: Nested configuration for transcription-specific options
//   - SentimentAnalysisConfig: Enables sentiment analysis (empty struct is sufficient)
//
// Example:
//
//	config := BatchTranscriptionConfig{
//	    Type: "transcription",
//	    TranscriptionConfig: TranscriptionConfig{
//	        Language:        "en",
//	        Diarization:     "speaker",
//	        AdditionalVocab: []AdditionalVocabItem{{Content: "Speechmatics"}, {Content: "transcription"}},
//	        EnableEntities:  true,
//	    },
//	    SentimentAnalysisConfig: SentimentAnalysisConfig{},
//	}
type BatchTranscriptionConfig struct {
	// Type specifies the type of job (typically "transcription")
	Type string `json:"type"`
	// TranscriptionConfig contains the nested transcription configuration options
	TranscriptionConfig TranscriptionConfig `json:"transcription_config"`
	// SentimentAnalysisConfig enables sentiment analysis when present
	// An empty struct is sufficient to enable sentiment analysis
	SentimentAnalysisConfig *SentimentAnalysisConfig `json:"sentiment_analysis_config,omitempty"`
}

// RealtimeTranscriptionConfig holds configuration options for real-time transcription.
// Real-time transcription processes audio streams as they arrive, providing immediate results.
//
// Fields:
//   - Language: Language code for transcription
//   - EnablePartials: Send partial transcription results as audio is being processed
//   - MaxDelay: Maximum processing delay in seconds for real-time performance
//   - AdditionalVocab: Custom vocabulary words for better accuracy
//
// Example:
//
//	config := RealtimeTranscriptionConfig{
//	    Language:       "en",
//	    EnablePartials: true,
//	    MaxDelay:       2.0,
//	    AdditionalVocab: []string{"real-time", "streaming"},
//	}
type RealtimeTranscriptionConfig struct {
	// Language specifies the language code for transcription (e.g., "en" for English).
	Language string
	// EnablePartials indicates whether partial transcription results should be sent.
	EnablePartials bool
	// MaxDelay sets the maximum delay in seconds for real-time processing.
	MaxDelay float64
	// AdditionalVocab provides a list of custom vocabulary words to improve recognition.
	AdditionalVocab []string
}

// RealtimeTranscript represents a real-time transcription result.
// This contains the transcribed text and metadata about the transcription.
//
// Fields:
//   - Transcript: The actual transcribed text
//   - Language: The language of the transcription
//   - Timestamp: When the transcription was generated
//   - Confidence: How confident the system is in the transcription (0.0 to 1.0)
type RealtimeTranscript struct {
	// The transcribed text
	Transcript string `json:"transcript"`
	// Language of the transcription
	Language string `json:"language"`
	// Timestamp of the result
	Timestamp time.Time `json:"timestamp"`
	// Confidence score (0.0 to 1.0)
	Confidence float64 `json:"confidence,omitempty"`
}

// RealtimeError represents an error from the real-time API.
// This provides detailed information when something goes wrong during real-time processing.
//
// Fields:
//   - Type: The type/category of error
//   - Message: Human-readable error message
//   - Code: Specific error code for programmatic handling
type RealtimeError struct {
	// Error type
	Type string `json:"type"`
	// Error message
	Message string `json:"message"`
	// Error code
	Code string `json:"code,omitempty"`
}
