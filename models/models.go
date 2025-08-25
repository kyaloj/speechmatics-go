package models

import "time"

// AudioConfig represents the configuration for audio processing
type AudioConfig struct {
	Language                 string `json:"language"`
	Encoding                 string `json:"encoding"`
	SampleRate               int    `json:"sample_rate"`
	EnablePartials           bool   `json:"enable_partials"`
	EnableEntities           bool   `json:"enable_entities"`
	Punctuate                bool   `json:"punctuate"`
	EnableSpeakerDiarization bool   `json:"enable_speaker_diarization"`
}

// BatchJob represents a batch transcription job
type BatchJob struct {
	ID          string      `json:"id"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
	Error       *string     `json:"error,omitempty"`
	Config      AudioConfig `json:"config"`
}

// TranscriptResult represents the result of a transcription
type TranscriptResult struct {
	ID       string    `json:"id"`
	JobID    string    `json:"job_id"`
	Text     string    `json:"text"`
	Language string    `json:"language"`
	Duration float64   `json:"duration"`
	Words    []Word    `json:"words,omitempty"`
	Speakers []Speaker `json:"speakers,omitempty"`
}

// Word represents a word in the transcript
type Word struct {
	Text       string  `json:"text"`
	StartTime  float64 `json:"start_time"`
	EndTime    float64 `json:"end_time"`
	Confidence float64 `json:"confidence"`
	Speaker    *int    `json:"speaker,omitempty"`
}

// Speaker represents a speaker in the transcript
type Speaker struct {
	ID    int     `json:"id"`
	Name  *string `json:"name,omitempty"`
	Words []Word  `json:"words"`
}

// RealtimeMessage represents a message in real-time transcription
type RealtimeMessage struct {
	Message  string             `json:"message"`
	Metadata *MessageMetadata   `json:"metadata,omitempty"`
	Results  []TranscriptResult `json:"results,omitempty"`
}

// MessageMetadata contains metadata for real-time messages
type MessageMetadata struct {
	TransactionID string `json:"transaction_id"`
	RequestID     string `json:"request_id"`
	AudioFormat   string `json:"audio_format"`
	Language      string `json:"language"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}
