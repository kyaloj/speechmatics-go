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

// SentimentAnalysisSegment represents a segment in the sentiment analysis results
type SentimentAnalysisSegment struct {
	StartTime  float64 `json:"start_time"`
	EndTime    float64 `json:"end_time"`
	Text       string  `json:"text"`
	Sentiment  string  `json:"sentiment"` // String values like "positive", "neutral", "negative"
	Speaker    string  `json:"speaker"`   // Speaker identifier (e.g., "S1", "S2")
	Confidence float64 `json:"confidence,omitempty"`
}

// SpeakerSentimentCount contains sentiment counts for a specific speaker
type SpeakerSentimentCount struct {
	Speaker       string `json:"speaker"`
	PositiveCount int    `json:"positive_count"`
	NeutralCount  int    `json:"neutral_count"`
	NegativeCount int    `json:"negative_count"`
}

// OverallSentimentCount contains overall sentiment counts across all speakers
type OverallSentimentCount struct {
	PositiveCount int `json:"positive_count"`
	NeutralCount  int `json:"neutral_count"`
	NegativeCount int `json:"negative_count"`
}

// SentimentAnalysisSummary represents the overall sentiment analysis summary
type SentimentAnalysisSummary struct {
	Overall  OverallSentimentCount   `json:"overall"`
	Speakers []SpeakerSentimentCount `json:"speakers,omitempty"`
}

// SentimentAnalysis represents the top-level sentiment analysis results
type SentimentAnalysis struct {
	Segments []SentimentAnalysisSegment `json:"segments,omitempty"`
	Summary  SentimentAnalysisSummary   `json:"summary,omitempty"`
}

// TranscriptResult represents the result of a transcription
type TranscriptResult struct {
	Format            string                 `json:"format"`
	Job               JobInfo                `json:"job"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	Results           []TranscriptItem       `json:"results,omitempty"`
	SentimentAnalysis *SentimentAnalysis     `json:"sentiment_analysis,omitempty"`
}

// JobInfo represents information about a transcription job
type JobInfo struct {
	ID        string  `json:"id"`
	CreatedAt string  `json:"created_at"`
	DataName  string  `json:"data_name"`
	Duration  float64 `json:"duration"`
	Status    string  `json:"status"`
}

// TranscriptItem represents an item in the transcript results array
type TranscriptItem struct {
	Type         string           `json:"type"`
	StartTime    float64          `json:"start_time,omitempty"`
	EndTime      float64          `json:"end_time,omitempty"`
	Alternatives []Alternative    `json:"alternatives,omitempty"`
	EntityClass  string           `json:"entity_class,omitempty"`
	SpokenForm   []TranscriptItem `json:"spoken_form,omitempty"`
	WrittenForm  []TranscriptItem `json:"written_form,omitempty"`
	AttachesTo   string           `json:"attaches_to,omitempty"`
	IsEOS        bool             `json:"is_eos,omitempty"`
}

// Alternative represents an alternative transcription for a word
type Alternative struct {
	Confidence float64    `json:"confidence"`
	Content    string     `json:"content"`
	Language   string     `json:"language,omitempty"`
	Speaker    string     `json:"speaker,omitempty"`
	Sentiment  *Sentiment `json:"sentiment,omitempty"`
}

// Sentiment represents sentiment analysis information for a segment of text
type Sentiment struct {
	Score      float64 `json:"score"`      // Score between -1.0 (negative) and 1.0 (positive)
	Label      string  `json:"label"`      // Typically "positive", "negative", or "neutral"
	Confidence float64 `json:"confidence"` // Confidence in the sentiment analysis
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
