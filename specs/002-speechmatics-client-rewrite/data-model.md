# Data Model: Speechmatics Go Client Rewrite

**Branch**: `002-speechmatics-client-rewrite` | **Date**: 2025-02-09 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

This document defines the complete data model for the Speechmatics Go client rewrite. All struct field names use Go conventions (PascalCase), and all JSON tags use snake_case to match the Speechmatics API exactly. Optional fields use `omitempty`. Pointer types are used for configs that are enabled by presence alone (an empty JSON object = enabled, absent = disabled).

---

## Table of Contents

1. [Connection and Authentication](#1-connection-and-authentication)
2. [Batch Job Configuration (Request Models)](#2-batch-job-configuration-request-models)
3. [Batch Response Models](#3-batch-response-models)
4. [Real-Time Message Models](#4-real-time-message-models)
5. [Error Types](#5-error-types)
6. [Entity Relationship Diagram](#6-entity-relationship-diagram)

---

## 1. Connection and Authentication

### ConnectionSettings

Top-level configuration for connecting to the Speechmatics API. Holds base URLs, API key, and the management platform URL used for JWT generation. Environment variables `SPEECHMATICS_API_KEY`, `SPEECHMATICS_BATCH_URL`, and `SPEECHMATICS_RT_URL` provide defaults when fields are empty.

**Package**: `client`

```go
type ConnectionSettings struct {
    // BatchURL is the base URL for the batch transcription API.
    // Falls back to SPEECHMATICS_BATCH_URL env var if empty.
    // Example: "https://asr.api.speechmatics.com/v2"
    BatchURL string

    // RealtimeURL is the base URL for the real-time transcription WebSocket API.
    // Falls back to SPEECHMATICS_RT_URL env var if empty.
    // Example: "wss://eu2.rt.speechmatics.com/v2"
    RealtimeURL string

    // APIKey is the long-lived API key for authentication.
    // Falls back to SPEECHMATICS_API_KEY env var if empty.
    APIKey string

    // ManagementPlatformURL is the base URL for the Speechmatics management platform,
    // used for JWT temporary key generation.
    // Default: "https://mp.speechmatics.com"
    ManagementPlatformURL string
}
```

**Relationships**: Used by `BatchClient` and `RealTimeClient` constructors. Passed to `AuthProvider` implementations for API key resolution.

---

### AuthProvider (Interface)

Pluggable authentication interface. All clients accept an `AuthProvider` to obtain Bearer tokens for requests. This allows swapping between direct API key auth and JWT temporary key auth without changing application logic.

**Package**: `client`

```go
type AuthProvider interface {
    // GetToken returns a valid Bearer token string for use in API requests.
    // Implementations are responsible for caching, refreshing, and thread safety.
    GetToken(ctx context.Context) (string, error)
}
```

**Relationships**: Implemented by `APIKeyAuth` and `JWTAuth`. Consumed by `BatchClient` and `RealTimeClient`.

---

### APIKeyAuth

Simplest `AuthProvider` implementation. Returns the API key directly as a Bearer token. Reads from the `SPEECHMATICS_API_KEY` environment variable when `APIKey` is empty.

**Package**: `client`

```go
type APIKeyAuth struct {
    // APIKey is the long-lived Speechmatics API key.
    // If empty, reads from the SPEECHMATICS_API_KEY environment variable.
    APIKey string
}
```

**Implements**: `AuthProvider`

```go
func (a *APIKeyAuth) GetToken(ctx context.Context) (string, error)
```

**Behavior**:
- If `APIKey` is non-empty, returns it directly.
- If `APIKey` is empty, reads `SPEECHMATICS_API_KEY` from the environment.
- Returns an error if no API key is available from either source.

---

### JWTAuth

`AuthProvider` implementation that exchanges a long-lived API key for a short-lived JWT via the Speechmatics management platform. Caches the JWT and automatically refreshes it before expiry. Thread-safe via mutex.

**Package**: `client`

```go
type JWTAuth struct {
    // APIKey is the long-lived API key used to generate temporary JWTs.
    // If empty, reads from the SPEECHMATICS_API_KEY environment variable.
    APIKey string

    // ManagementPlatformURL is the base URL for JWT generation.
    // Default: "https://mp.speechmatics.com"
    ManagementPlatformURL string

    // TTL is the requested token time-to-live in seconds.
    // The management platform may cap this value.
    TTL int

    // Type is the token type: "batch" for batch API access, "rt" for real-time API access.
    Type string

    // mu protects cachedToken and tokenExpiry for concurrent access.
    mu sync.RWMutex

    // cachedToken is the most recently obtained JWT.
    cachedToken string

    // tokenExpiry is when the cached token expires.
    tokenExpiry time.Time
}
```

**Implements**: `AuthProvider`

```go
func (j *JWTAuth) GetToken(ctx context.Context) (string, error)
```

**Behavior**:
- Acquires a read lock to check if the cached token is still valid (with a safety margin before expiry).
- If valid, returns the cached token.
- If expired or absent, acquires a write lock and calls `POST {ManagementPlatformURL}/v1/api_keys` with the API key, TTL, and type to obtain a new JWT.
- Caches the new token and its expiry time.
- Returns an error if the API key is missing or the management platform request fails.

**JWT Generation Request** (sent to management platform):
```json
{
    "ttl": 3600,
    "type": "batch"
}
```

**JWT Generation Response** (from management platform):
```json
{
    "key_value": "eyJhbGciOiJSUzI1NiIs..."
}
```

---

## 2. Batch Job Configuration (Request Models)

### BatchJobConfig

Top-level configuration for submitting a batch transcription job. Sent as the `config` part of the multipart form data POST to `/v2/jobs`. All sub-configs that are enabled by mere presence (empty JSON object) use pointer types with `omitempty`.

**Package**: `models`

```go
type BatchJobConfig struct {
    // Type is the job type. Always "transcription".
    Type string `json:"type"`

    // TranscriptionConfig holds core transcription settings.
    TranscriptionConfig TranscriptionConfig `json:"transcription_config"`

    // SentimentAnalysisConfig enables sentiment analysis when non-nil.
    // An empty object {} in JSON is sufficient to enable the feature.
    SentimentAnalysisConfig *SentimentAnalysisConfig `json:"sentiment_analysis_config,omitempty"`

    // SummarizationConfig configures transcript summarization.
    SummarizationConfig *SummarizationConfig `json:"summarization_config,omitempty"`

    // AutoChaptersConfig enables automatic chapter detection when non-nil.
    // An empty object {} in JSON is sufficient to enable the feature.
    AutoChaptersConfig *AutoChaptersConfig `json:"auto_chapters_config,omitempty"`

    // TopicDetectionConfig configures topic detection.
    TopicDetectionConfig *TopicDetectionConfig `json:"topic_detection_config,omitempty"`

    // TranslationConfig configures translation of the transcript.
    TranslationConfig *TranslationConfig `json:"translation_config,omitempty"`

    // LanguageIdentificationConfig configures automatic language identification.
    LanguageIdentificationConfig *LanguageIdentificationConfig `json:"language_identification_config,omitempty"`

    // AudioEventsConfig configures detection of non-speech audio events.
    AudioEventsConfig *AudioEventsConfig `json:"audio_events_config,omitempty"`

    // AudioFilteringConfig configures audio-level filtering.
    AudioFilteringConfig *AudioFilteringConfig `json:"audio_filtering_config,omitempty"`

    // TranscriptFilteringConfig configures transcript-level filtering.
    TranscriptFilteringConfig *TranscriptFilteringConfig `json:"transcript_filtering_config,omitempty"`

    // FetchData provides a URL to fetch the audio from instead of uploading directly.
    FetchData *FetchData `json:"fetch_data,omitempty"`

    // NotificationConfig is a list of webhook notification endpoints.
    NotificationConfig []NotificationEntry `json:"notification_config,omitempty"`

    // Tracking holds user-defined metadata for the job.
    Tracking *Tracking `json:"tracking,omitempty"`

    // SRTOverrides configures SRT subtitle output formatting.
    SRTOverrides *SRTOverrides `json:"srt_overrides,omitempty"`
}
```

**Relationships**: Contains `TranscriptionConfig` (required), and optional pointers to all sub-config types. Serialized to JSON and included as the `config` field in the multipart job submission request.

---

### TranscriptionConfig

Core transcription settings shared by batch and real-time modes. Controls language, accuracy, diarization, vocabulary, entities, and punctuation behavior.

**Package**: `models`

```go
type TranscriptionConfig struct {
    // Language is the BCP-47 language code for transcription (e.g., "en", "es", "fr").
    Language string `json:"language"`

    // OperatingPoint controls the accuracy vs. speed trade-off.
    // Valid values: "enhanced" (higher accuracy, slower), "standard" (balanced).
    OperatingPoint string `json:"operating_point,omitempty"`

    // Diarization sets the diarization mode.
    // Valid values: "speaker" (speaker diarization), "channel" (channel diarization), "" (disabled).
    Diarization string `json:"diarization,omitempty"`

    // Domain restricts the language model to a specific domain (e.g., "finance").
    Domain string `json:"domain,omitempty"`

    // OutputLocale sets the locale for output formatting (e.g., "en-US", "en-GB").
    OutputLocale string `json:"output_locale,omitempty"`

    // AdditionalVocab provides custom vocabulary items to improve recognition accuracy.
    AdditionalVocab []AdditionalVocabItem `json:"additional_vocab,omitempty"`

    // EnableEntities enables named entity recognition in transcription output.
    EnableEntities bool `json:"enable_entities,omitempty"`

    // PunctuationOverrides customizes punctuation behavior.
    PunctuationOverrides *PunctuationOverrides `json:"punctuation_overrides,omitempty"`

    // SpeakerDiarizationConfig provides fine-grained control over speaker diarization.
    SpeakerDiarizationConfig *SpeakerDiarizationConfig `json:"speaker_diarization_config,omitempty"`

    // ChannelDiarizationLabels provides labels for channel-based diarization.
    ChannelDiarizationLabels []ChannelDiarizationLabel `json:"channel_diarization_labels,omitempty"`
}
```

**Relationships**: Embedded in `BatchJobConfig` and extended by `RTTranscriptionConfig` for real-time use.

---

### AdditionalVocabItem

A custom vocabulary entry. The `Content` field is the word or phrase; `SoundsLike` provides optional pronunciation hints.

**Package**: `models`

```go
type AdditionalVocabItem struct {
    // Content is the vocabulary word or phrase to add.
    Content string `json:"content"`

    // SoundsLike provides pronunciation hints (e.g., ["spe ch mat iks"] for "Speechmatics").
    SoundsLike []string `json:"sounds_like,omitempty"`
}
```

**Relationships**: Used in `TranscriptionConfig.AdditionalVocab` and `RTTranscriptionConfig.AdditionalVocab`.

---

### SpeakerDiarizationConfig

Fine-grained control over speaker diarization behavior.

**Package**: `models`

```go
type SpeakerDiarizationConfig struct {
    // SpeakerSensitivity controls how aggressively the system splits speakers.
    // Range: 0.0 to 1.0. Higher values = more speakers detected.
    SpeakerSensitivity float64 `json:"speaker_sensitivity,omitempty"`

    // PreferCurrentSpeaker biases toward continuing with the current speaker
    // rather than switching to a new one.
    PreferCurrentSpeaker bool `json:"prefer_current_speaker,omitempty"`
}
```

**Relationships**: Optional field in `TranscriptionConfig`.

---

### ChannelDiarizationLabel

Label for a specific audio channel in channel-based diarization.

**Package**: `models`

```go
type ChannelDiarizationLabel struct {
    // Channel is the zero-based channel index.
    Channel int `json:"channel"`

    // Label is the human-readable label for this channel (e.g., "Agent", "Customer").
    Label string `json:"label"`
}
```

**Relationships**: Used in `TranscriptionConfig.ChannelDiarizationLabels`.

---

### PunctuationOverrides

Controls punctuation insertion behavior in the transcript.

**Package**: `models`

```go
type PunctuationOverrides struct {
    // Sensitivity controls how aggressively punctuation is inserted.
    // Range: 0.0 to 1.0. Higher values = more punctuation.
    Sensitivity float64 `json:"sensitivity,omitempty"`

    // PermittedMarks restricts which punctuation marks are allowed in output.
    // If empty, all marks are permitted.
    PermittedMarks []string `json:"permitted_marks,omitempty"`
}
```

**Relationships**: Optional field in `TranscriptionConfig`.

---

### SentimentAnalysisConfig

Enables sentiment analysis. This is an empty struct; its mere presence (as `{}` in JSON) activates the feature.

**Package**: `models`

```go
type SentimentAnalysisConfig struct{}
```

**Relationships**: Optional pointer field in `BatchJobConfig`. Non-nil = enabled, nil = disabled.

---

### AutoChaptersConfig

Enables automatic chapter detection. This is an empty struct; its mere presence (as `{}` in JSON) activates the feature.

**Package**: `models`

```go
type AutoChaptersConfig struct{}
```

**Relationships**: Optional pointer field in `BatchJobConfig`. Non-nil = enabled, nil = disabled.

---

### SummarizationConfig

Configures transcript summarization. Controls the type, length, and content interpretation of the generated summary.

**Package**: `models`

```go
type SummarizationConfig struct {
    // ContentType describes the type of content being summarized.
    // Valid values: "auto", "informative", "conversational".
    ContentType string `json:"content_type,omitempty"`

    // SummaryLength controls the length of the generated summary.
    // Valid values: "brief", "detailed".
    SummaryLength string `json:"summary_length,omitempty"`

    // SummaryType controls the format of the generated summary.
    // Valid values: "paragraphs", "bullets".
    SummaryType string `json:"summary_type,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`.

---

### TopicDetectionConfig

Configures topic detection. Optionally accepts a list of custom topics to detect.

**Package**: `models`

```go
type TopicDetectionConfig struct {
    // Topics is an optional list of custom topics to detect.
    // If empty, the API uses its built-in topic taxonomy.
    Topics []string `json:"topics,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`.

---

### TranslationConfig

Configures translation of the transcript into one or more target languages.

**Package**: `models`

```go
type TranslationConfig struct {
    // TargetLanguages is a list of BCP-47 language codes to translate into (e.g., ["es", "fr"]).
    TargetLanguages []string `json:"target_languages"`

    // EnablePartials enables partial translation results (real-time only).
    EnablePartials bool `json:"enable_partials,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig` and `RTTranscriptionConfig`.

---

### LanguageIdentificationConfig

Configures automatic language identification for multi-language audio.

**Package**: `models`

```go
type LanguageIdentificationConfig struct {
    // ExpectedLanguages is a list of BCP-47 language codes that may be present in the audio.
    ExpectedLanguages []string `json:"expected_languages,omitempty"`

    // LowConfidenceAction controls behavior when language identification confidence is low.
    // Valid values: "allow", "reject".
    LowConfidenceAction string `json:"low_confidence_action,omitempty"`

    // DefaultLanguage is the fallback language when identification confidence is low
    // and LowConfidenceAction is "allow".
    DefaultLanguage string `json:"default_language,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`.

---

### AudioEventsConfig

Configures detection of non-speech audio events (e.g., music, laughter, applause).

**Package**: `models`

```go
type AudioEventsConfig struct {
    // Types is a list of audio event types to detect.
    // If empty, all supported event types are detected.
    Types []string `json:"types,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig` and `RTTranscriptionConfig`.

---

### AudioFilteringConfig

Configures audio-level filtering to suppress low-volume segments.

**Package**: `models`

```go
type AudioFilteringConfig struct {
    // VolumeThreshold sets the minimum volume level (in dBFS) for audio to be processed.
    // Segments below this threshold are excluded from transcription.
    VolumeThreshold int `json:"volume_threshold,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig` and `RTTranscriptionConfig`.

---

### TranscriptFilteringConfig

Configures transcript-level filtering to clean up output text.

**Package**: `models`

```go
type TranscriptFilteringConfig struct {
    // RemoveDisfluencies removes filler words (e.g., "um", "uh") from the transcript.
    RemoveDisfluencies bool `json:"remove_disfluencies,omitempty"`

    // Replacements is a list of pattern-based text replacements applied to the transcript.
    Replacements []Replacement `json:"replacements,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig` and `RTTranscriptionConfig`.

---

### Replacement

A pattern-based text replacement rule for transcript filtering.

**Package**: `models`

```go
type Replacement struct {
    // Pattern is the regex pattern to match in the transcript text.
    Pattern string `json:"pattern"`

    // Replacement is the text to substitute for matches.
    Replacement string `json:"replacement"`
}
```

**Relationships**: Used in `TranscriptFilteringConfig.Replacements`.

---

### FetchData

Specifies a remote URL from which the Speechmatics API should fetch the audio file, instead of requiring a direct upload. Used for files larger than the upload limit or when audio is hosted remotely.

**Package**: `models`

```go
type FetchData struct {
    // URL is the remote location of the audio file.
    URL string `json:"url"`

    // AuthHeaders is a list of HTTP headers to include when fetching the audio.
    // Format: ["Header-Name: value", ...].
    AuthHeaders []string `json:"auth_headers,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`. When present, the job submission omits the `data_file` multipart part.

---

### NotificationEntry

A webhook notification endpoint. The API calls this URL when the job reaches certain states.

**Package**: `models`

```go
type NotificationEntry struct {
    // URL is the webhook endpoint to notify.
    URL string `json:"url"`

    // Contents is a list of content types to include in the notification payload.
    // Valid values: "transcript", "transcript.txt", "transcript.srt".
    Contents []string `json:"contents,omitempty"`

    // Method is the HTTP method to use for the notification.
    // Valid values: "post", "put". Default: "post".
    Method string `json:"method,omitempty"`

    // AuthHeaders is a list of HTTP headers to include in the notification request.
    // Format: ["Header-Name: value", ...].
    AuthHeaders []string `json:"auth_headers,omitempty"`
}
```

**Relationships**: Used in `BatchJobConfig.NotificationConfig` (slice).

---

### Tracking

User-defined metadata attached to a batch job for organizational purposes.

**Package**: `models`

```go
type Tracking struct {
    // Title is a human-readable title for the job.
    Title string `json:"title,omitempty"`

    // Reference is an external reference ID (e.g., your system's order ID).
    Reference string `json:"reference,omitempty"`

    // Tags is a list of freeform tags for categorization.
    Tags []string `json:"tags,omitempty"`

    // Details is an arbitrary key-value map for additional metadata.
    Details map[string]interface{} `json:"details,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`.

---

### SRTOverrides

Configures SRT subtitle output formatting when retrieving transcripts in SRT format.

**Package**: `models`

```go
type SRTOverrides struct {
    // MaxLineLength sets the maximum number of characters per subtitle line.
    MaxLineLength int `json:"max_line_length,omitempty"`

    // MaxLines sets the maximum number of lines per subtitle entry.
    MaxLines int `json:"max_lines,omitempty"`
}
```

**Relationships**: Optional pointer field in `BatchJobConfig`.

---

## 3. Batch Response Models

### TranscriptResult

Top-level response from a batch transcription job. Contains the transcript results along with all optional speech intelligence outputs.

**Package**: `models`

```go
type TranscriptResult struct {
    // Format is the response format identifier (e.g., "2.9").
    Format string `json:"format"`

    // Job contains metadata about the transcription job.
    Job JobInfo `json:"job"`

    // Metadata contains additional response metadata from the API.
    Metadata map[string]interface{} `json:"metadata,omitempty"`

    // Results is the ordered list of transcript items (words, punctuation, entities).
    Results []ResultItem `json:"results,omitempty"`

    // SentimentAnalysis contains sentiment analysis results when enabled.
    SentimentAnalysis *SentimentAnalysis `json:"sentiment_analysis,omitempty"`

    // Topics contains topic detection results when enabled.
    Topics *Topics `json:"topics,omitempty"`

    // Chapters contains auto-chapter results when enabled.
    Chapters []Chapter `json:"chapters,omitempty"`

    // Summary contains the transcript summary when summarization is enabled.
    Summary *Summary `json:"summary,omitempty"`

    // Translations maps target language codes to translated segments.
    Translations map[string][]TranslationSegment `json:"translations,omitempty"`

    // AudioEvents contains detected non-speech audio events.
    AudioEvents []AudioEvent `json:"audio_events,omitempty"`

    // AudioEventSummary maps event type names to aggregate statistics.
    AudioEventSummary map[string]AudioEventStats `json:"audio_event_summary,omitempty"`
}
```

**Relationships**: Contains `JobInfo`, `ResultItem` (slice), and optional `SentimentAnalysis`, `Topics`, `Chapter` (slice), `Summary`, `TranslationSegment` (map of slices), `AudioEvent` (slice), `AudioEventStats` (map).

---

### JobInfo

Metadata about a batch transcription job.

**Package**: `models`

```go
type JobInfo struct {
    // ID is the unique job identifier.
    ID string `json:"id"`

    // CreatedAt is the ISO 8601 timestamp when the job was created.
    CreatedAt string `json:"created_at"`

    // DataName is the name of the audio file that was submitted.
    DataName string `json:"data_name"`

    // Duration is the audio duration in seconds.
    Duration float64 `json:"duration"`

    // Status is the current job status.
    // Valid values: "running", "done", "rejected", "deleted".
    Status string `json:"status"`
}
```

**Relationships**: Embedded in `TranscriptResult`.

---

### ResultItem

A single item in the transcript results array. Represents a word, punctuation mark, or named entity with timing, alternatives, and speaker attribution.

**Package**: `models`

```go
type ResultItem struct {
    // Type is the item type: "word", "punctuation", or "entity".
    Type string `json:"type"`

    // StartTime is the start time of the item in seconds from the beginning of the audio.
    StartTime float64 `json:"start_time,omitempty"`

    // EndTime is the end time of the item in seconds from the beginning of the audio.
    EndTime float64 `json:"end_time,omitempty"`

    // Alternatives contains one or more recognition hypotheses, ordered by confidence.
    Alternatives []Alternative `json:"alternatives,omitempty"`

    // EntityClass is the entity classification (e.g., "person", "location", "date").
    // Only present when Type is "entity".
    EntityClass string `json:"entity_class,omitempty"`

    // SpokenForm contains the spoken representation of an entity.
    // Only present when Type is "entity".
    SpokenForm []ResultItem `json:"spoken_form,omitempty"`

    // WrittenForm contains the written representation of an entity.
    // Only present when Type is "entity".
    WrittenForm []ResultItem `json:"written_form,omitempty"`

    // AttachesTo indicates which adjacent word the punctuation attaches to.
    // Valid values: "previous", "next". Only present when Type is "punctuation".
    AttachesTo string `json:"attaches_to,omitempty"`

    // IsEOS indicates whether this punctuation mark is an end-of-sentence marker.
    IsEOS bool `json:"is_eos,omitempty"`

    // Volume is the audio volume level in dBFS for this segment.
    Volume float64 `json:"volume,omitempty"`

    // Speaker is the speaker label (e.g., "S1", "S2") when diarization is enabled.
    Speaker string `json:"speaker,omitempty"`

    // Channel is the audio channel identifier when channel diarization is used.
    Channel string `json:"channel,omitempty"`
}
```

**Relationships**: Used in `TranscriptResult.Results` (slice), `TranscriptMessage.Results` (slice), and self-referentially in `SpokenForm`/`WrittenForm` for entity items.

---

### Alternative

A single recognition hypothesis for a transcript item, with confidence score and optional metadata.

**Package**: `models`

```go
type Alternative struct {
    // Confidence is the recognition confidence score (0.0 to 1.0).
    Confidence float64 `json:"confidence"`

    // Content is the recognized text content.
    Content string `json:"content"`

    // Language is the BCP-47 language code of this alternative.
    // Present when language identification is enabled.
    Language string `json:"language,omitempty"`

    // Speaker is the speaker label for this alternative.
    Speaker string `json:"speaker,omitempty"`

    // Tags contains additional classification tags.
    Tags []string `json:"tags,omitempty"`
}
```

**Relationships**: Used in `ResultItem.Alternatives` (slice).

---

### SentimentAnalysis

Top-level sentiment analysis results containing per-segment sentiments and an aggregate summary.

**Package**: `models`

```go
type SentimentAnalysis struct {
    // Segments contains per-segment sentiment analysis results.
    Segments []SentimentSegment `json:"segments,omitempty"`

    // Summary contains aggregate sentiment counts.
    Summary SentimentSummary `json:"summary,omitempty"`
}
```

**Relationships**: Optional pointer field in `TranscriptResult`. Contains `SentimentSegment` (slice) and `SentimentSummary`.

---

### SentimentSegment

Sentiment analysis for a single segment of the transcript.

**Package**: `models`

```go
type SentimentSegment struct {
    // StartTime is the start time of the segment in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the segment in seconds.
    EndTime float64 `json:"end_time"`

    // Text is the transcript text for this segment.
    Text string `json:"text"`

    // Sentiment is the sentiment label: "positive", "neutral", or "negative".
    Sentiment string `json:"sentiment"`

    // Confidence is the confidence score for the sentiment classification (0.0 to 1.0).
    Confidence float64 `json:"confidence,omitempty"`

    // Speaker is the speaker label for this segment when diarization is enabled.
    Speaker string `json:"speaker,omitempty"`
}
```

**Relationships**: Used in `SentimentAnalysis.Segments` (slice).

---

### SentimentSummary

Aggregate sentiment counts across all segments and optionally broken down by speaker.

**Package**: `models`

```go
type SentimentSummary struct {
    // Overall contains aggregate sentiment counts across all speakers.
    Overall SentimentCounts `json:"overall"`

    // Speakers contains per-speaker sentiment count breakdowns.
    Speakers []SpeakerSentimentCounts `json:"speakers,omitempty"`
}
```

**Relationships**: Embedded in `SentimentAnalysis`. Contains `SentimentCounts` and `SpeakerSentimentCounts` (slice).

---

### SentimentCounts

Aggregate counts of positive, neutral, and negative sentiment segments.

**Package**: `models`

```go
type SentimentCounts struct {
    // PositiveCount is the number of segments classified as positive.
    PositiveCount int `json:"positive_count"`

    // NeutralCount is the number of segments classified as neutral.
    NeutralCount int `json:"neutral_count"`

    // NegativeCount is the number of segments classified as negative.
    NegativeCount int `json:"negative_count"`
}
```

**Relationships**: Embedded in `SentimentSummary.Overall` and composed into `SpeakerSentimentCounts`.

---

### SpeakerSentimentCounts

Per-speaker sentiment counts. Embeds `SentimentCounts` and adds a speaker identifier.

**Package**: `models`

```go
type SpeakerSentimentCounts struct {
    // Speaker is the speaker label (e.g., "S1", "S2").
    Speaker string `json:"speaker"`

    // SentimentCounts is embedded to provide positive_count, neutral_count, negative_count.
    SentimentCounts
}
```

**Relationships**: Used in `SentimentSummary.Speakers` (slice). Embeds `SentimentCounts`.

**JSON output example** (due to embedding, counts appear at the same level as `speaker`):
```json
{
    "speaker": "S1",
    "positive_count": 5,
    "neutral_count": 3,
    "negative_count": 1
}
```

---

### Topics

Top-level topic detection results.

**Package**: `models`

```go
type Topics struct {
    // Segments contains per-segment topic detection results.
    Segments []TopicSegment `json:"segments,omitempty"`

    // Summary maps topic names to their occurrence counts.
    Summary map[string]int `json:"summary,omitempty"`
}
```

**Relationships**: Optional pointer field in `TranscriptResult`. Contains `TopicSegment` (slice).

---

### TopicSegment

A segment of text with its detected topics.

**Package**: `models`

```go
type TopicSegment struct {
    // Text is the transcript text for this segment.
    Text string `json:"text"`

    // StartTime is the start time of the segment in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the segment in seconds.
    EndTime float64 `json:"end_time"`

    // Topics is the list of topics detected in this segment.
    Topics []TopicItem `json:"topics,omitempty"`
}
```

**Relationships**: Used in `Topics.Segments` (slice). Contains `TopicItem` (slice).

---

### TopicItem

A single detected topic within a segment.

**Package**: `models`

```go
type TopicItem struct {
    // Topic is the detected topic name.
    Topic string `json:"topic"`
}
```

**Relationships**: Used in `TopicSegment.Topics` (slice).

---

### Chapter

An automatically detected chapter within the transcript.

**Package**: `models`

```go
type Chapter struct {
    // Title is the auto-generated chapter title.
    Title string `json:"title"`

    // Summary is the auto-generated chapter summary.
    Summary string `json:"summary"`

    // StartTime is the start time of the chapter in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the chapter in seconds.
    EndTime float64 `json:"end_time"`
}
```

**Relationships**: Used in `TranscriptResult.Chapters` (slice).

---

### Summary

The generated transcript summary.

**Package**: `models`

```go
type Summary struct {
    // Content is the generated summary text.
    Content string `json:"content"`
}
```

**Relationships**: Optional pointer field in `TranscriptResult`.

---

### TranslationSegment

A translated segment of the transcript.

**Package**: `models`

```go
type TranslationSegment struct {
    // Content is the translated text.
    Content string `json:"content"`

    // StartTime is the start time of the segment in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the segment in seconds.
    EndTime float64 `json:"end_time"`

    // Speaker is the speaker label for this segment when diarization is enabled.
    Speaker string `json:"speaker,omitempty"`
}
```

**Relationships**: Used in `TranscriptResult.Translations` (map values) and `TranslationMessage.Results` (slice).

---

### AudioEvent

A detected non-speech audio event (e.g., music, laughter, applause).

**Package**: `models`

```go
type AudioEvent struct {
    // Type is the event type (e.g., "music", "laughter", "applause").
    Type string `json:"type"`

    // StartTime is the start time of the event in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the event in seconds.
    EndTime float64 `json:"end_time"`

    // Confidence is the detection confidence score (0.0 to 1.0).
    Confidence float64 `json:"confidence,omitempty"`

    // Channel is the audio channel identifier.
    Channel string `json:"channel,omitempty"`
}
```

**Relationships**: Used in `TranscriptResult.AudioEvents` (slice) and `AudioEventMessage.Event`.

---

### AudioEventStats

Aggregate statistics for a specific audio event type.

**Package**: `models`

```go
type AudioEventStats struct {
    // Count is the total number of occurrences of this event type.
    Count int `json:"count"`

    // TotalDuration is the total duration of all occurrences in seconds.
    TotalDuration float64 `json:"total_duration"`
}
```

**Relationships**: Used in `TranscriptResult.AudioEventSummary` (map values).

---

## 4. Real-Time Message Models

### AudioFormat

Describes the audio format for a real-time transcription session. Sent as part of `StartRecognitionMessage`.

**Package**: `models`

```go
type AudioFormat struct {
    // Type is the audio format type: "raw" for raw PCM audio, "file" for file-based audio.
    Type string `json:"type"`

    // Encoding is the audio encoding. Required when Type is "raw".
    // Valid values: "pcm_s16le", "pcm_f32le", "mulaw".
    Encoding string `json:"encoding,omitempty"`

    // SampleRate is the audio sample rate in Hz. Required when Type is "raw".
    // Common values: 8000, 16000, 44100, 48000.
    SampleRate int `json:"sample_rate,omitempty"`
}
```

**Relationships**: Used in `StartRecognitionMessage.AudioFormat`.

---

### RTTranscriptionConfig

Real-time transcription configuration. Extends the base `TranscriptionConfig` fields with real-time-specific options like partial results, max delay, and conversation handling.

**Package**: `models`

```go
type RTTranscriptionConfig struct {
    // Language is the BCP-47 language code for transcription.
    Language string `json:"language"`

    // OperatingPoint controls accuracy vs. speed ("enhanced" or "standard").
    OperatingPoint string `json:"operating_point,omitempty"`

    // Diarization sets the diarization mode ("speaker", "channel", or "").
    Diarization string `json:"diarization,omitempty"`

    // Domain restricts the language model to a specific domain.
    Domain string `json:"domain,omitempty"`

    // OutputLocale sets the locale for output formatting.
    OutputLocale string `json:"output_locale,omitempty"`

    // AdditionalVocab provides custom vocabulary items.
    AdditionalVocab []AdditionalVocabItem `json:"additional_vocab,omitempty"`

    // EnableEntities enables named entity recognition.
    EnableEntities bool `json:"enable_entities,omitempty"`

    // PunctuationOverrides customizes punctuation behavior.
    PunctuationOverrides *PunctuationOverrides `json:"punctuation_overrides,omitempty"`

    // SpeakerDiarizationConfig provides fine-grained speaker diarization control.
    SpeakerDiarizationConfig *SpeakerDiarizationConfig `json:"speaker_diarization_config,omitempty"`

    // ChannelDiarizationLabels provides labels for channel diarization.
    ChannelDiarizationLabels []ChannelDiarizationLabel `json:"channel_diarization_labels,omitempty"`

    // EnablePartials enables partial (in-progress) transcript results.
    EnablePartials bool `json:"enable_partials,omitempty"`

    // MaxDelay is the maximum delay in seconds before the server must produce output.
    MaxDelay float64 `json:"max_delay,omitempty"`

    // MaxDelayMode controls how max_delay is applied.
    // Valid values: "fixed", "flexible".
    MaxDelayMode string `json:"max_delay_mode,omitempty"`

    // ConversationConfig configures conversation-mode settings.
    ConversationConfig *ConversationConfig `json:"conversation_config,omitempty"`

    // AudioFilteringConfig configures audio-level filtering.
    AudioFilteringConfig *AudioFilteringConfig `json:"audio_filtering_config,omitempty"`

    // TranscriptFilteringConfig configures transcript-level filtering.
    TranscriptFilteringConfig *TranscriptFilteringConfig `json:"transcript_filtering_config,omitempty"`

    // TranslationConfig configures real-time translation.
    TranslationConfig *TranslationConfig `json:"translation_config,omitempty"`

    // AudioEventsConfig configures audio event detection.
    AudioEventsConfig *AudioEventsConfig `json:"audio_events_config,omitempty"`
}
```

**Relationships**: Used in `StartRecognitionMessage.TranscriptionConfig` and `SetRecognitionConfigMessage.TranscriptionConfig`. Shares sub-config types with batch models.

**Design note**: `RTTranscriptionConfig` duplicates the base `TranscriptionConfig` fields rather than embedding it. This is intentional because Go struct embedding would cause the fields to serialize under a nested `transcription_config` key in JSON, whereas the real-time API expects all fields at the same level within the `transcription_config` object of a `StartRecognition` message.

---

### ConversationConfig

Configures conversation-mode behavior for real-time sessions.

**Package**: `models`

```go
type ConversationConfig struct {
    // EndOfUtteranceSilenceTrigger is the duration of silence (in seconds) that triggers
    // the end of an utterance in conversation mode.
    EndOfUtteranceSilenceTrigger float64 `json:"end_of_utterance_silence_trigger,omitempty"`
}
```

**Relationships**: Optional pointer field in `RTTranscriptionConfig`.

---

### Client-to-Server Messages

#### StartRecognitionMessage

Sent by the client to initiate a real-time transcription session. Must be the first message sent after the WebSocket connection is established.

**Package**: `models`

```go
type StartRecognitionMessage struct {
    // Message is the message type identifier. Always "StartRecognition".
    Message string `json:"message"`

    // AudioFormat describes the format of audio that will be sent.
    AudioFormat AudioFormat `json:"audio_format"`

    // TranscriptionConfig holds the transcription settings for this session.
    TranscriptionConfig RTTranscriptionConfig `json:"transcription_config"`
}
```

**Relationships**: Contains `AudioFormat` and `RTTranscriptionConfig`.

---

#### EndOfStreamMessage

Sent by the client to signal that no more audio will be sent. The server will finish processing any remaining audio and then send `EndOfTranscript`.

**Package**: `models`

```go
type EndOfStreamMessage struct {
    // Message is the message type identifier. Always "EndOfStream".
    Message string `json:"message"`

    // LastSeqNo is the sequence number of the last audio chunk sent.
    // The client must track this as audio is sent.
    LastSeqNo int `json:"last_seq_no"`
}
```

---

#### ForceEndOfUtteranceMessage

Sent by the client to force the server to finalize the current utterance immediately, producing an `AddTranscript` for any buffered audio.

**Package**: `models`

```go
type ForceEndOfUtteranceMessage struct {
    // Message is the message type identifier. Always "ForceEndOfUtterance".
    Message string `json:"message"`

    // Channel optionally specifies which channel to force end-of-utterance on.
    // Omit for single-channel audio.
    Channel string `json:"channel,omitempty"`
}
```

---

#### SetRecognitionConfigMessage

Sent by the client to update transcription settings mid-session without restarting the connection.

**Package**: `models`

```go
type SetRecognitionConfigMessage struct {
    // Message is the message type identifier. Always "SetRecognitionConfig".
    Message string `json:"message"`

    // TranscriptionConfig holds the updated transcription settings.
    TranscriptionConfig RTTranscriptionConfig `json:"transcription_config"`
}
```

**Relationships**: Contains `RTTranscriptionConfig`.

---

### Server-to-Client Messages

#### RecognitionStartedMessage

Sent by the server to confirm that the session has been successfully initialized.

**Package**: `models`

```go
type RecognitionStartedMessage struct {
    // Message is the message type identifier. Always "RecognitionStarted".
    Message string `json:"message"`

    // ID is the unique session identifier.
    ID string `json:"id"`

    // LanguagePackInfo provides information about the language model being used.
    LanguagePackInfo LanguagePackInfo `json:"language_pack_info"`
}
```

**Relationships**: Contains `LanguagePackInfo`.

---

#### LanguagePackInfo

Information about the language model used for the real-time session.

**Package**: `models`

```go
type LanguagePackInfo struct {
    // LanguageDescription is a human-readable description of the language (e.g., "English").
    LanguageDescription string `json:"language_description"`

    // WordDelimiter is the character used to separate words (e.g., " " for most languages).
    WordDelimiter string `json:"word_delimiter"`

    // WritingDirection is the text writing direction: "left-to-right" or "right-to-left".
    WritingDirection string `json:"writing_direction"`
}
```

**Relationships**: Embedded in `RecognitionStartedMessage`.

---

#### AudioAddedMessage

Sent by the server to acknowledge receipt of an audio chunk.

**Package**: `models`

```go
type AudioAddedMessage struct {
    // Message is the message type identifier. Always "AudioAdded".
    Message string `json:"message"`

    // SeqNo is the sequence number of the acknowledged audio chunk.
    SeqNo int `json:"seq_no"`
}
```

---

#### TranscriptMessage

Sent by the server for both finalized transcripts (`AddTranscript`) and partial transcripts (`AddPartialTranscript`). The `Message` field distinguishes between the two.

**Package**: `models`

```go
type TranscriptMessage struct {
    // Message is the message type identifier.
    // "AddTranscript" for finalized results, "AddPartialTranscript" for partial results.
    Message string `json:"message"`

    // Format is the response format identifier (e.g., "2.9").
    Format string `json:"format,omitempty"`

    // Metadata contains timing information for this transcript segment.
    Metadata TranscriptMetadata `json:"metadata"`

    // Transcript is the plain text content of this transcript segment.
    Transcript string `json:"transcript"`

    // Results is the detailed list of transcript items with timing and confidence.
    Results []ResultItem `json:"results,omitempty"`

    // Channel is the audio channel identifier when channel diarization is used.
    Channel string `json:"channel,omitempty"`
}
```

**Relationships**: Contains `TranscriptMetadata` and `ResultItem` (slice). Reuses the same `ResultItem` type as batch responses.

---

#### TranscriptMetadata

Timing metadata for a real-time transcript segment.

**Package**: `models`

```go
type TranscriptMetadata struct {
    // StartTime is the start time of the transcript segment in seconds.
    StartTime float64 `json:"start_time"`

    // EndTime is the end time of the transcript segment in seconds.
    EndTime float64 `json:"end_time"`
}
```

**Relationships**: Embedded in `TranscriptMessage` and `EndOfUtteranceMessage`.

---

#### TranslationMessage

Sent by the server for both finalized translations (`AddTranslation`) and partial translations (`AddPartialTranslation`). The `Message` field distinguishes between the two.

**Package**: `models`

```go
type TranslationMessage struct {
    // Message is the message type identifier.
    // "AddTranslation" for finalized results, "AddPartialTranslation" for partial results.
    Message string `json:"message"`

    // Format is the response format identifier.
    Format string `json:"format,omitempty"`

    // Language is the BCP-47 language code of the translation.
    Language string `json:"language"`

    // Results is the list of translated segments.
    Results []TranslationSegment `json:"results,omitempty"`
}
```

**Relationships**: Contains `TranslationSegment` (slice, shared with batch response models).

---

#### EndOfUtteranceMessage

Sent by the server to signal the end of a natural utterance boundary.

**Package**: `models`

```go
type EndOfUtteranceMessage struct {
    // Message is the message type identifier. Always "EndOfUtterance".
    Message string `json:"message"`

    // Metadata contains timing information for the completed utterance.
    Metadata TranscriptMetadata `json:"metadata"`

    // Channel is the audio channel identifier when channel diarization is used.
    Channel string `json:"channel,omitempty"`
}
```

**Relationships**: Contains `TranscriptMetadata`.

---

#### EndOfTranscriptMessage

Sent by the server after processing all audio following an `EndOfStream`. Signals that the session is complete and the WebSocket can be closed.

**Package**: `models`

```go
type EndOfTranscriptMessage struct {
    // Message is the message type identifier. Always "EndOfTranscript".
    Message string `json:"message"`
}
```

---

#### AudioEventMessage

Sent by the server when a non-speech audio event is detected. Used for both `AudioEventStarted` and `AudioEventEnded` message types.

**Package**: `models`

```go
type AudioEventMessage struct {
    // Message is the message type identifier.
    // "AudioEventStarted" when an event begins, "AudioEventEnded" when it ends.
    Message string `json:"message"`

    // Event contains the audio event details.
    Event AudioEvent `json:"event"`
}
```

**Relationships**: Contains `AudioEvent` (shared with batch response models).

---

#### InfoMessage

Sent by the server to provide informational status updates about the session.

**Package**: `models`

```go
type InfoMessage struct {
    // Message is the message type identifier. Always "Info".
    Message string `json:"message"`

    // Type is the info message category (e.g., "recognition_quality", "model_redirect").
    Type string `json:"type"`

    // Quality is the recognition quality level (e.g., "good", "poor").
    // Present when Type is "recognition_quality".
    Quality string `json:"quality,omitempty"`

    // Reason is a human-readable explanation.
    Reason string `json:"reason,omitempty"`

    // Code is a machine-readable info code.
    Code int `json:"code,omitempty"`

    // SeqNo is the audio sequence number this info relates to.
    SeqNo int `json:"seq_no,omitempty"`

    // Usage is the number of seconds of audio processed.
    Usage int `json:"usage,omitempty"`

    // Quota is the remaining quota in seconds.
    Quota int `json:"quota,omitempty"`
}
```

---

#### WarningMessage

Sent by the server to warn about potential issues in the session.

**Package**: `models`

```go
type WarningMessage struct {
    // Message is the message type identifier. Always "Warning".
    Message string `json:"message"`

    // Type is the warning category (e.g., "duration_limit").
    Type string `json:"type"`

    // Reason is a human-readable explanation of the warning.
    Reason string `json:"reason,omitempty"`

    // Code is a machine-readable warning code.
    Code int `json:"code,omitempty"`

    // DurationLimit is the maximum session duration in seconds.
    // Present when Type is "duration_limit".
    DurationLimit float64 `json:"duration_limit,omitempty"`
}
```

---

#### ErrorMessage

Sent by the server when an error occurs during the session. The WebSocket connection is typically closed after an error.

**Package**: `models`

```go
type ErrorMessage struct {
    // Message is the message type identifier. Always "Error".
    Message string `json:"message"`

    // Type is the error category (e.g., "invalid_message", "not_authorised").
    Type string `json:"type"`

    // Reason is a human-readable explanation of the error.
    Reason string `json:"reason,omitempty"`

    // Code is a machine-readable error code.
    Code int `json:"code,omitempty"`
}
```

---

## 5. Error Types

### APIError

Represents an error response from the Speechmatics HTTP API (batch endpoints). Implements the `error` interface and wraps an optional inner error for error chaining with `errors.Is`/`errors.As`.

**Package**: `client`

```go
type APIError struct {
    // StatusCode is the HTTP status code returned by the API.
    StatusCode int

    // Message is the human-readable error message from the API.
    Message string

    // Err is the wrapped inner error (if any) for error chaining.
    Err error
}
```

```go
func (e *APIError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("speechmatics API error (HTTP %d): %s: %v", e.StatusCode, e.Message, e.Err)
    }
    return fmt.Sprintf("speechmatics API error (HTTP %d): %s", e.StatusCode, e.Message)
}

func (e *APIError) Unwrap() error {
    return e.Err
}
```

**Usage**: Returned by `BatchClient` methods when the API returns a non-2xx status code. Callers can use `errors.As` to extract the status code for retry logic (e.g., 429 rate limiting).

---

### WebSocketCloseError

Represents a WebSocket close event with a typed close code from the Speechmatics real-time API. Implements the `error` interface.

**Package**: `client`

```go
type WebSocketCloseError struct {
    // Code is the WebSocket close code (e.g., 4001, 4003, 4008).
    Code int

    // Type is the close type from the Speechmatics API (e.g., "not_authorised", "quota_exceeded").
    Type string

    // Reason is the human-readable close reason.
    Reason string
}
```

```go
func (e *WebSocketCloseError) Error() string {
    return fmt.Sprintf("speechmatics WebSocket closed (code %d, type %s): %s", e.Code, e.Type, e.Reason)
}
```

**Usage**: Returned by `RealTimeClient` when the server closes the WebSocket connection with an application-level close code.

---

## 6. Entity Relationship Diagram

```
ConnectionSettings ─────────────┬──────────────► BatchClient
                                │                   │
                                │                   ├── uses AuthProvider.GetToken()
                                │                   ├── sends BatchJobConfig (multipart POST)
                                │                   ├── receives TranscriptResult
                                │                   └── returns APIError on failure
                                │
                                └──────────────► RealTimeClient
                                                    │
                                                    ├── uses AuthProvider.GetToken()
                                                    ├── sends StartRecognitionMessage
                                                    │       ├── AudioFormat
                                                    │       └── RTTranscriptionConfig
                                                    │               ├── AdditionalVocabItem[]
                                                    │               ├── PunctuationOverrides
                                                    │               ├── SpeakerDiarizationConfig
                                                    │               ├── ConversationConfig
                                                    │               ├── AudioFilteringConfig
                                                    │               ├── TranscriptFilteringConfig
                                                    │               ├── TranslationConfig
                                                    │               └── AudioEventsConfig
                                                    ├── sends binary audio frames
                                                    ├── sends EndOfStreamMessage
                                                    ├── sends ForceEndOfUtteranceMessage
                                                    ├── sends SetRecognitionConfigMessage
                                                    ├── receives RecognitionStartedMessage
                                                    │       └── LanguagePackInfo
                                                    ├── receives AudioAddedMessage
                                                    ├── receives TranscriptMessage
                                                    │       ├── TranscriptMetadata
                                                    │       └── ResultItem[]
                                                    │               └── Alternative[]
                                                    ├── receives TranslationMessage
                                                    │       └── TranslationSegment[]
                                                    ├── receives EndOfUtteranceMessage
                                                    ├── receives EndOfTranscriptMessage
                                                    ├── receives AudioEventMessage
                                                    │       └── AudioEvent
                                                    ├── receives InfoMessage
                                                    ├── receives WarningMessage
                                                    ├── receives ErrorMessage
                                                    └── returns WebSocketCloseError on close


AuthProvider (interface)
    ├── APIKeyAuth (direct API key as Bearer token)
    └── JWTAuth (temporary JWT via management platform)


BatchJobConfig
    ├── TranscriptionConfig (required)
    │       ├── AdditionalVocabItem[]
    │       ├── PunctuationOverrides*
    │       ├── SpeakerDiarizationConfig*
    │       └── ChannelDiarizationLabel[]
    ├── SentimentAnalysisConfig* (empty struct = enabled)
    ├── SummarizationConfig*
    ├── AutoChaptersConfig* (empty struct = enabled)
    ├── TopicDetectionConfig*
    ├── TranslationConfig*
    ├── LanguageIdentificationConfig*
    ├── AudioEventsConfig*
    ├── AudioFilteringConfig*
    ├── TranscriptFilteringConfig*
    │       └── Replacement[]
    ├── FetchData*
    ├── NotificationEntry[]
    ├── Tracking*
    └── SRTOverrides*


TranscriptResult
    ├── JobInfo
    ├── ResultItem[]
    │       ├── Alternative[]
    │       ├── SpokenForm[] (self-referential, for entities)
    │       └── WrittenForm[] (self-referential, for entities)
    ├── SentimentAnalysis*
    │       ├── SentimentSegment[]
    │       └── SentimentSummary
    │               ├── SentimentCounts
    │               └── SpeakerSentimentCounts[] (embeds SentimentCounts)
    ├── Topics*
    │       └── TopicSegment[]
    │               └── TopicItem[]
    ├── Chapter[]
    ├── Summary*
    ├── Translations map[string][]TranslationSegment
    ├── AudioEvent[]
    └── AudioEventSummary map[string]AudioEventStats
```

---

## Design Decisions

### Pointer types for presence-based activation

`SentimentAnalysisConfig` and `AutoChaptersConfig` are empty structs used as pointer fields with `omitempty`. When non-nil, they serialize to `{}` in JSON, which tells the API to enable the feature. When nil, the field is omitted entirely.

```go
// Sentiment analysis enabled:
config := &BatchJobConfig{
    SentimentAnalysisConfig: &SentimentAnalysisConfig{},
}
// JSON: {"sentiment_analysis_config": {}, ...}

// Sentiment analysis disabled:
config := &BatchJobConfig{}
// JSON: {...}  (no sentiment_analysis_config key)
```

### RTTranscriptionConfig does not embed TranscriptionConfig

`RTTranscriptionConfig` deliberately duplicates the fields from `TranscriptionConfig` rather than embedding it. Go struct embedding causes the embedded struct's fields to be nested under a key matching the embedded type's JSON tag during marshaling. Since the real-time API expects all transcription config fields at the same level, embedding would produce incorrect JSON structure. The duplication is a trade-off for correct serialization without custom marshalers.

### Shared types between batch and real-time

The following types are shared between batch responses and real-time messages to avoid duplication:
- `ResultItem` and `Alternative` -- used in both `TranscriptResult.Results` and `TranscriptMessage.Results`
- `TranslationSegment` -- used in both `TranscriptResult.Translations` and `TranslationMessage.Results`
- `AudioEvent` -- used in both `TranscriptResult.AudioEvents` and `AudioEventMessage.Event`
- `AdditionalVocabItem`, `PunctuationOverrides`, `SpeakerDiarizationConfig`, `AudioFilteringConfig`, `TranscriptFilteringConfig`, `TranslationConfig`, `AudioEventsConfig` -- used in both `BatchJobConfig` sub-configs and `RTTranscriptionConfig`

### Error types live in the client package

`APIError` and `WebSocketCloseError` are defined in the `client` package (not `models`) because they are transport-specific concerns tied to the HTTP and WebSocket client implementations. The `models` package contains only data structures for serialization.

### JSON tags use snake_case matching the Speechmatics API

All JSON tags use exact snake_case field names from the Speechmatics API documentation. This ensures that `json.Marshal` and `json.Unmarshal` produce and consume JSON that matches the API contract without any custom marshaling logic.
