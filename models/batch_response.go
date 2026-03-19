package models

import "encoding/json"

// TranscriptResult represents the top-level response from the Speechmatics
// batch transcription API. It contains the transcript results along with
// optional enrichments such as sentiment analysis, topics, chapters,
// summaries, translations, and audio events.
type TranscriptResult struct {
	// Format is the response format identifier (e.g. "2.9").
	Format string `json:"format"`

	// Job contains metadata about the transcription job.
	Job JobInfo `json:"job"`

	// Metadata contains arbitrary key-value metadata associated with the job.
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Results contains the ordered list of transcript result items.
	Results []ResultItem `json:"results,omitempty"`

	// SentimentAnalysis contains sentiment analysis results when enabled.
	SentimentAnalysis *SentimentAnalysis `json:"sentiment_analysis,omitempty"`

	// Topics contains topic detection results when enabled.
	Topics *Topics `json:"topics,omitempty"`

	// Chapters contains auto-chaptering results when enabled.
	Chapters []Chapter `json:"chapters,omitempty"`

	// Summary contains the summarization result when enabled.
	Summary *Summary `json:"summary,omitempty"`

	// Translations maps target language codes to their translated segments.
	Translations map[string][]TranslationSegment `json:"translations,omitempty"`

	// AudioEvents contains detected audio events such as music or applause.
	AudioEvents []AudioEvent `json:"audio_events,omitempty"`

	// AudioEventSummary maps audio event types to aggregate statistics.
	AudioEventSummary map[string]AudioEventStats `json:"audio_event_summary,omitempty"`
}

// JobInfo contains metadata about a batch transcription job.
type JobInfo struct {
	// ID is the unique identifier for the job.
	ID string `json:"id,omitempty"`

	// CreatedAt is the ISO 8601 timestamp when the job was created.
	CreatedAt string `json:"created_at,omitempty"`

	// DataName is the name of the input audio file.
	DataName string `json:"data_name,omitempty"`

	// Duration is the length of the audio in seconds.
	Duration float64 `json:"duration,omitempty"`

	// Status is the current job status (e.g. "running", "done").
	Status string `json:"status,omitempty"`
}

// ResultItem represents a single item in the transcript results. It can be
// a word, punctuation, entity, or other transcript element. Entity results
// may contain nested SpokenForm and WrittenForm items.
type ResultItem struct {
	// Type is the kind of result (e.g. "word", "punctuation", "entity").
	Type string `json:"type,omitempty"`

	// StartTime is the start time of the item in seconds from the beginning of the audio.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the item in seconds from the beginning of the audio.
	EndTime float64 `json:"end_time,omitempty"`

	// Alternatives contains the possible transcriptions for this item,
	// ordered by confidence.
	Alternatives []Alternative `json:"alternatives,omitempty"`

	// EntityClass is the entity classification (e.g. "date", "money") when
	// the result type is "entity".
	EntityClass string `json:"entity_class,omitempty"`

	// SpokenForm contains the spoken representation of an entity.
	SpokenForm []ResultItem `json:"spoken_form,omitempty"`

	// WrittenForm contains the written representation of an entity.
	WrittenForm []ResultItem `json:"written_form,omitempty"`

	// AttachesTo indicates which adjacent word punctuation attaches to
	// (e.g. "previous", "next").
	AttachesTo string `json:"attaches_to,omitempty"`

	// IsEOS indicates whether this item marks the end of a sentence.
	IsEOS bool `json:"is_eos,omitempty"`

	// Volume is the audio volume level for this item.
	Volume float64 `json:"volume,omitempty"`

	// Speaker is the speaker label assigned by diarization.
	Speaker string `json:"speaker,omitempty"`

	// Channel is the audio channel identifier for multi-channel audio.
	Channel string `json:"channel,omitempty"`
}

// Alternative represents a single transcription hypothesis for a result item.
type Alternative struct {
	// Confidence is the confidence score for this alternative, between 0 and 1.
	Confidence float64 `json:"confidence,omitempty"`

	// Content is the text content of this alternative.
	Content string `json:"content,omitempty"`

	// Language is the detected language code for this alternative.
	Language string `json:"language,omitempty"`

	// Speaker is the speaker label assigned to this alternative.
	Speaker string `json:"speaker,omitempty"`

	// Tags contains additional classification tags for this alternative.
	Tags []string `json:"tags,omitempty"`
}

// SentimentAnalysis contains the full sentiment analysis results, including
// per-segment sentiments and an overall summary.
type SentimentAnalysis struct {
	// Segments contains the per-segment sentiment analysis results.
	Segments []SentimentSegment `json:"segments,omitempty"`

	// Summary contains aggregated sentiment counts.
	Summary SentimentSummary `json:"summary,omitempty"`
}

// SentimentSegment represents sentiment analysis for a single segment of text.
type SentimentSegment struct {
	// StartTime is the start time of the segment in seconds.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the segment in seconds.
	EndTime float64 `json:"end_time,omitempty"`

	// Text is the transcript text for this segment.
	Text string `json:"text,omitempty"`

	// Sentiment is the detected sentiment label (e.g. "positive", "negative", "neutral").
	Sentiment string `json:"sentiment,omitempty"`

	// Confidence is the confidence score for the sentiment classification.
	Confidence float64 `json:"confidence,omitempty"`

	// Speaker is the speaker label for this segment.
	Speaker string `json:"speaker,omitempty"`
}

// SentimentSummary contains aggregated sentiment counts across the entire
// transcript and optionally per speaker.
type SentimentSummary struct {
	// Overall contains the total sentiment counts across all speakers.
	Overall SentimentCounts `json:"overall,omitempty"`

	// Speakers contains per-speaker sentiment breakdowns.
	Speakers []SpeakerSentimentCounts `json:"speakers,omitempty"`
}

// SentimentCounts holds the number of positive, neutral, and negative
// sentiment segments.
type SentimentCounts struct {
	// PositiveCount is the number of segments classified as positive.
	PositiveCount int `json:"positive_count,omitempty"`

	// NeutralCount is the number of segments classified as neutral.
	NeutralCount int `json:"neutral_count,omitempty"`

	// NegativeCount is the number of segments classified as negative.
	NegativeCount int `json:"negative_count,omitempty"`
}

// SpeakerSentimentCounts associates a speaker label with their sentiment
// counts. The SentimentCounts fields are embedded so they serialize at the
// same JSON level as the Speaker field.
type SpeakerSentimentCounts struct {
	// Speaker is the speaker label.
	Speaker string `json:"speaker,omitempty"`

	// SentimentCounts holds the positive, neutral, and negative counts
	// for this speaker.
	SentimentCounts
}

// Topics contains topic detection results, including per-segment topics
// and a summary mapping topic names to occurrence counts.
type Topics struct {
	// Segments contains the per-segment topic detection results.
	Segments []TopicSegment `json:"segments,omitempty"`

	// Summary maps each detected topic name to the number of segments
	// it appears in. Speechmatics may return this as map[string]int (older
	// versions) or map[string]object (v14.8.0+). The custom UnmarshalJSON
	// handles both formats transparently.
	Summary map[string]int `json:"summary,omitempty"`
}

// topicsRaw is used internally for flexible unmarshaling of Topics.
type topicsRaw struct {
	Segments []TopicSegment                `json:"segments,omitempty"`
	Summary  map[string]json.RawMessage    `json:"summary,omitempty"`
}

// UnmarshalJSON handles both old (map[string]int) and new (map[string]object)
// formats for the topics summary field. Older Speechmatics versions return
// {"topic": count}, newer versions return {"topic": {"count": n, ...}}.
func (t *Topics) UnmarshalJSON(data []byte) error {
	var raw topicsRaw
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	t.Segments = raw.Segments
	t.Summary = make(map[string]int, len(raw.Summary))

	for topicName, val := range raw.Summary {
		// Try int first (old format: "Greetings": 1)
		var count int
		if err := json.Unmarshal(val, &count); err == nil {
			t.Summary[topicName] = count
			continue
		}

		// Try object (new format: "Greetings": {"count": 3, ...})
		var obj map[string]interface{}
		if err := json.Unmarshal(val, &obj); err == nil {
			if c, ok := obj["count"]; ok {
				if n, ok := c.(float64); ok {
					t.Summary[topicName] = int(n)
					continue
				}
			}
			// Object without count field — topic was detected, default to 1
			t.Summary[topicName] = 1
			continue
		}

		// Unknown format — default to 1
		t.Summary[topicName] = 1
	}

	return nil
}

// TopicSegment represents topic detection for a single segment of transcript text.
type TopicSegment struct {
	// Text is the transcript text for this segment.
	Text string `json:"text,omitempty"`

	// StartTime is the start time of the segment in seconds.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the segment in seconds.
	EndTime float64 `json:"end_time,omitempty"`

	// Topics contains the topics detected in this segment.
	Topics []TopicItem `json:"topics,omitempty"`
}

// TopicItem represents a single detected topic.
type TopicItem struct {
	// Topic is the name of the detected topic.
	Topic string `json:"topic,omitempty"`
}

// Chapter represents an automatically detected chapter in the transcript.
type Chapter struct {
	// Title is the generated title for this chapter.
	Title string `json:"title,omitempty"`

	// Summary is the generated summary for this chapter.
	Summary string `json:"summary,omitempty"`

	// StartTime is the start time of the chapter in seconds.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the chapter in seconds.
	EndTime float64 `json:"end_time,omitempty"`
}

// Summary contains the generated summary of the entire transcript.
type Summary struct {
	// Content is the generated summary text.
	Content string `json:"content,omitempty"`
}

// TranslationSegment represents a single translated segment of the transcript
// in a target language.
type TranslationSegment struct {
	// Content is the translated text content.
	Content string `json:"content,omitempty"`

	// StartTime is the start time of the original segment in seconds.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the original segment in seconds.
	EndTime float64 `json:"end_time,omitempty"`

	// Speaker is the speaker label for the original segment.
	Speaker string `json:"speaker,omitempty"`
}

// AudioEvent represents a detected audio event such as music, laughter,
// or applause.
type AudioEvent struct {
	// Type is the kind of audio event (e.g. "music", "laughter", "applause").
	Type string `json:"type,omitempty"`

	// StartTime is the start time of the audio event in seconds.
	StartTime float64 `json:"start_time,omitempty"`

	// EndTime is the end time of the audio event in seconds.
	EndTime float64 `json:"end_time,omitempty"`

	// Confidence is the confidence score for the audio event detection.
	Confidence float64 `json:"confidence,omitempty"`

	// Channel is the audio channel where the event was detected.
	Channel string `json:"channel,omitempty"`
}

// AudioEventStats contains aggregate statistics for a specific type of
// audio event.
type AudioEventStats struct {
	// Count is the total number of occurrences of this event type.
	Count int `json:"count,omitempty"`

	// TotalDuration is the combined duration of all occurrences in seconds.
	TotalDuration float64 `json:"total_duration,omitempty"`
}

// DiscoveryFeatures represents the response from the feature discovery endpoint.
type DiscoveryFeatures struct {
	// Batch contains available batch transcription features per language.
	Batch map[string]LanguageFeatures `json:"batch,omitempty"`

	// Realtime contains available real-time transcription features per language.
	Realtime map[string]LanguageFeatures `json:"realtime,omitempty"`
}

// LanguageFeatures describes the features available for a specific language.
type LanguageFeatures struct {
	// Diarization lists supported diarization modes (e.g., "speaker", "channel").
	Diarization []string `json:"diarization,omitempty"`

	// Features lists supported feature names (e.g., "sentiment_analysis", "summarization").
	Features []string `json:"features,omitempty"`

	// TranslationPairs lists supported translation target languages.
	TranslationPairs []string `json:"translation_pairs,omitempty"`
}
