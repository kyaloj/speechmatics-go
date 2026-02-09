package models

// BatchJobConfig represents the top-level configuration for a batch transcription job
// submitted to the Speechmatics API. It contains the transcription settings along with
// optional feature configs that are enabled by their presence in the request.
type BatchJobConfig struct {
	// Type specifies the type of job, typically "transcription".
	Type string `json:"type"`

	// TranscriptionConfig holds the core transcription settings such as language,
	// operating point, and diarization options.
	TranscriptionConfig TranscriptionConfig `json:"transcription_config"`

	// SentimentAnalysisConfig enables sentiment analysis when present.
	// Use a pointer to an empty struct so that omitempty omits it when nil.
	SentimentAnalysisConfig *SentimentAnalysisConfig `json:"sentiment_analysis_config,omitempty"`

	// SummarizationConfig enables and configures transcript summarization when present.
	SummarizationConfig *SummarizationConfig `json:"summarization_config,omitempty"`

	// AutoChaptersConfig enables automatic chapter detection when present.
	AutoChaptersConfig *AutoChaptersConfig `json:"auto_chapters_config,omitempty"`

	// TopicDetectionConfig enables and configures topic detection when present.
	TopicDetectionConfig *TopicDetectionConfig `json:"topic_detection_config,omitempty"`

	// TranslationConfig enables and configures translation when present.
	TranslationConfig *TranslationConfig `json:"translation_config,omitempty"`

	// LanguageIdentificationConfig enables and configures automatic language
	// identification when present.
	LanguageIdentificationConfig *LanguageIdentificationConfig `json:"language_identification_config,omitempty"`

	// AudioEventsConfig enables and configures audio event detection when present.
	AudioEventsConfig *AudioEventsConfig `json:"audio_events_config,omitempty"`

	// AudioFilteringConfig enables and configures audio filtering when present.
	AudioFilteringConfig *AudioFilteringConfig `json:"audio_filtering_config,omitempty"`

	// TranscriptFilteringConfig enables and configures transcript filtering when present.
	TranscriptFilteringConfig *TranscriptFilteringConfig `json:"transcript_filtering_config,omitempty"`

	// FetchData specifies a remote URL from which to fetch the audio file
	// instead of uploading it directly.
	FetchData *FetchData `json:"fetch_data,omitempty"`

	// NotificationConfig specifies one or more webhook endpoints to receive
	// job completion notifications.
	NotificationConfig []NotificationEntry `json:"notification_config,omitempty"`

	// Tracking contains user-defined metadata for tracking and identifying jobs.
	Tracking *Tracking `json:"tracking,omitempty"`

	// SRTOverrides configures formatting overrides for SRT subtitle output.
	SRTOverrides *SRTOverrides `json:"srt_overrides,omitempty"`
}

// TranscriptionConfig holds the core transcription settings for a batch job.
// Language is the only required field; all others are optional.
type TranscriptionConfig struct {
	// Language is the BCP-47 language code for the audio content (e.g. "en", "fr").
	// This is the only required field.
	Language string `json:"language"`

	// OperatingPoint selects the transcription accuracy level.
	// Valid values are "standard" and "enhanced".
	OperatingPoint string `json:"operating_point,omitempty"`

	// Diarization enables speaker diarization. Set to "speaker" to enable
	// speaker-attributed transcription.
	Diarization string `json:"diarization,omitempty"`

	// Domain specifies a specialized language model domain (e.g. "finance").
	Domain string `json:"domain,omitempty"`

	// OutputLocale specifies the locale for the output transcript formatting.
	OutputLocale string `json:"output_locale,omitempty"`

	// AdditionalVocab provides a list of custom vocabulary items to improve
	// recognition of uncommon or domain-specific words.
	AdditionalVocab []AdditionalVocabItem `json:"additional_vocab,omitempty"`

	// EnableEntities enables entity recognition in the transcript output.
	EnableEntities bool `json:"enable_entities,omitempty"`

	// PunctuationOverrides configures punctuation sensitivity and permitted marks.
	PunctuationOverrides *PunctuationOverrides `json:"punctuation_overrides,omitempty"`

	// SpeakerDiarizationConfig provides fine-grained control over speaker
	// diarization behavior.
	SpeakerDiarizationConfig *SpeakerDiarizationConfig `json:"speaker_diarization_config,omitempty"`

	// ChannelDiarizationLabels assigns human-readable labels to audio channels
	// when using channel-based diarization.
	ChannelDiarizationLabels []ChannelDiarizationLabel `json:"channel_diarization_labels,omitempty"`
}

// AdditionalVocabItem represents a custom vocabulary entry. Content is the word
// or phrase to boost recognition for, and SoundsLike provides optional phonetic
// hints to improve matching.
type AdditionalVocabItem struct {
	// Content is the word or phrase to add to the vocabulary.
	Content string `json:"content"`

	// SoundsLike provides phonetic hints for the vocabulary item.
	SoundsLike []string `json:"sounds_like,omitempty"`
}

// SpeakerDiarizationConfig provides fine-grained control over speaker diarization.
type SpeakerDiarizationConfig struct {
	// SpeakerSensitivity controls how aggressively the system splits speakers.
	// Higher values produce more speakers. Range is 0.0 to 1.0.
	SpeakerSensitivity float64 `json:"speaker_sensitivity,omitempty"`

	// PreferCurrentSpeaker when true, makes the system less likely to switch
	// speakers for short segments.
	PreferCurrentSpeaker bool `json:"prefer_current_speaker,omitempty"`
}

// ChannelDiarizationLabel assigns a human-readable label to an audio channel.
type ChannelDiarizationLabel struct {
	// Channel is the zero-based index of the audio channel.
	Channel int `json:"channel"`

	// Label is the human-readable name for the channel (e.g. "Agent", "Caller").
	Label string `json:"label"`
}

// PunctuationOverrides configures punctuation behavior in the transcript.
type PunctuationOverrides struct {
	// Sensitivity controls how aggressively punctuation is inserted.
	// Range is 0.0 to 1.0.
	Sensitivity float64 `json:"sensitivity,omitempty"`

	// PermittedMarks limits which punctuation characters may appear in output.
	PermittedMarks []string `json:"permitted_marks,omitempty"`
}

// SentimentAnalysisConfig enables sentiment analysis on the transcript.
// It is an empty struct; its presence alone in the request enables the feature.
type SentimentAnalysisConfig struct{}

// AutoChaptersConfig enables automatic chapter detection on the transcript.
// It is an empty struct; its presence alone in the request enables the feature.
type AutoChaptersConfig struct{}

// SummarizationConfig configures transcript summarization.
type SummarizationConfig struct {
	// ContentType specifies the type of content being summarized
	// (e.g. "informative", "conversational").
	ContentType string `json:"content_type,omitempty"`

	// SummaryLength controls the length of the generated summary
	// (e.g. "brief", "detailed").
	SummaryLength string `json:"summary_length,omitempty"`

	// SummaryType specifies the format of the summary
	// (e.g. "bullets", "paragraphs").
	SummaryType string `json:"summary_type,omitempty"`
}

// TopicDetectionConfig enables and configures topic detection.
type TopicDetectionConfig struct {
	// Topics is an optional list of expected topics to bias detection toward.
	Topics []string `json:"topics,omitempty"`
}

// TranslationConfig enables and configures translation of the transcript.
type TranslationConfig struct {
	// TargetLanguages specifies the BCP-47 language codes to translate into.
	TargetLanguages []string `json:"target_languages,omitempty"`

	// EnablePartials enables partial translation results as they become available.
	EnablePartials bool `json:"enable_partials,omitempty"`
}

// LanguageIdentificationConfig configures automatic language identification.
type LanguageIdentificationConfig struct {
	// ExpectedLanguages limits the set of languages the system will consider.
	ExpectedLanguages []string `json:"expected_languages,omitempty"`

	// LowConfidenceAction specifies what to do when language identification
	// confidence is low (e.g. "allow", "reject").
	LowConfidenceAction string `json:"low_confidence_action,omitempty"`

	// DefaultLanguage is the BCP-47 code to fall back to when identification
	// confidence is too low.
	DefaultLanguage string `json:"default_language,omitempty"`
}

// AudioEventsConfig enables and configures audio event detection.
type AudioEventsConfig struct {
	// Types specifies which audio event types to detect (e.g. "laughter", "applause").
	Types []string `json:"types,omitempty"`
}

// AudioFilteringConfig configures audio filtering to skip silent or
// low-volume segments.
type AudioFilteringConfig struct {
	// VolumeThreshold sets the minimum volume level below which audio segments
	// are filtered out.
	VolumeThreshold int `json:"volume_threshold,omitempty"`
}

// TranscriptFilteringConfig configures post-processing filters applied to the
// transcript output.
type TranscriptFilteringConfig struct {
	// RemoveDisfluencies when true, removes filler words like "um" and "uh"
	// from the transcript.
	RemoveDisfluencies bool `json:"remove_disfluencies,omitempty"`

	// Replacements specifies pattern-based text replacements to apply to
	// the transcript.
	Replacements []Replacement `json:"replacements,omitempty"`
}

// Replacement defines a text substitution rule for transcript filtering.
type Replacement struct {
	// Pattern is the regular expression or string pattern to match.
	Pattern string `json:"pattern"`

	// Replacement is the text to substitute in place of matched content.
	Replacement string `json:"replacement"`
}

// FetchData specifies a remote URL from which the Speechmatics API should
// fetch the audio file for processing.
type FetchData struct {
	// URL is the remote location of the audio file.
	URL string `json:"url"`

	// AuthHeaders provides authentication headers required to access the URL.
	AuthHeaders []string `json:"auth_headers,omitempty"`
}

// NotificationEntry configures a webhook endpoint to receive job completion
// notifications from the Speechmatics API.
type NotificationEntry struct {
	// URL is the webhook endpoint to notify.
	URL string `json:"url"`

	// Contents specifies which result types to include in the notification payload.
	Contents []string `json:"contents,omitempty"`

	// Method is the HTTP method to use for the notification (e.g. "post").
	Method string `json:"method,omitempty"`

	// AuthHeaders provides authentication headers to include in the notification request.
	AuthHeaders []string `json:"auth_headers,omitempty"`
}

// Tracking contains user-defined metadata for identifying and organizing
// batch transcription jobs.
type Tracking struct {
	// Title is a human-readable name for the job.
	Title string `json:"title,omitempty"`

	// Reference is a user-defined reference identifier for the job.
	Reference string `json:"reference,omitempty"`

	// Tags is a list of user-defined tags for categorizing the job.
	Tags []string `json:"tags,omitempty"`

	// Details holds arbitrary key-value metadata associated with the job.
	Details map[string]interface{} `json:"details,omitempty"`
}

// SRTOverrides configures formatting for SRT subtitle output.
type SRTOverrides struct {
	// MaxLineLength sets the maximum number of characters per subtitle line.
	MaxLineLength int `json:"max_line_length,omitempty"`

	// MaxLines sets the maximum number of lines per subtitle entry.
	MaxLines int `json:"max_lines,omitempty"`
}
