package models

// AudioFormat describes the format of the audio being sent for real-time
// transcription. The Type field is required (e.g. "raw", "file"); Encoding
// and SampleRate apply when Type is "raw".
type AudioFormat struct {
	// Type is the audio format type (e.g. "raw", "file").
	Type string `json:"type"`

	// Encoding is the audio encoding when Type is "raw" (e.g. "pcm_f32le", "pcm_s16le").
	Encoding string `json:"encoding,omitempty"`

	// SampleRate is the sample rate in Hz when Type is "raw" (e.g. 16000, 44100).
	SampleRate int `json:"sample_rate,omitempty"`
}

// RTTranscriptionConfig contains transcription settings for the real-time API.
// Unlike BatchTranscriptionConfig, this struct does NOT embed TranscriptionConfig
// because the real-time API expects all fields at the same JSON level (not nested
// under a "transcription_config" key within the config object).
type RTTranscriptionConfig struct {
	// Language is the BCP-47 language code for the transcription (e.g. "en", "fr").
	Language string `json:"language"`

	// OperatingPoint selects the transcription accuracy level ("standard" or "enhanced").
	OperatingPoint string `json:"operating_point,omitempty"`

	// Diarization enables speaker diarization. Use "speaker" to enable.
	Diarization string `json:"diarization,omitempty"`

	// Domain selects a domain-specific language model (e.g. "finance", "medical").
	Domain string `json:"domain,omitempty"`

	// OutputLocale sets the locale for formatting output (e.g. "en-US", "en-GB").
	OutputLocale string `json:"output_locale,omitempty"`

	// AdditionalVocab provides custom vocabulary items to improve recognition
	// of domain-specific terms.
	AdditionalVocab []AdditionalVocabItem `json:"additional_vocab,omitempty"`

	// EnableEntities enables entity recognition in the transcript output.
	EnableEntities bool `json:"enable_entities,omitempty"`

	// PunctuationOverrides configures custom punctuation behavior.
	PunctuationOverrides *PunctuationOverrides `json:"punctuation_overrides,omitempty"`

	// SpeakerDiarizationConfig configures speaker diarization parameters
	// such as expected speaker count.
	SpeakerDiarizationConfig *SpeakerDiarizationConfig `json:"speaker_diarization_config,omitempty"`

	// ChannelDiarizationLabels provides labels for multi-channel audio
	// diarization.
	ChannelDiarizationLabels []ChannelDiarizationLabel `json:"channel_diarization_labels,omitempty"`

	// EnablePartials enables partial transcript results that are updated
	// as more audio is processed.
	EnablePartials bool `json:"enable_partials,omitempty"`

	// MaxDelay is the maximum delay in seconds before the server must
	// produce a transcript result.
	MaxDelay float64 `json:"max_delay,omitempty"`

	// MaxDelayMode controls how max_delay is applied ("fixed" or "flexible").
	MaxDelayMode string `json:"max_delay_mode,omitempty"`

	// ConversationConfig configures conversation-specific settings such as
	// end-of-utterance silence triggers.
	ConversationConfig *ConversationConfig `json:"conversation_config,omitempty"`

	// AudioFilteringConfig configures audio filtering behavior such as
	// removing non-speech segments.
	AudioFilteringConfig *AudioFilteringConfig `json:"audio_filtering_config,omitempty"`

	// TranscriptFilteringConfig configures transcript filtering to remove
	// or modify certain transcript elements.
	TranscriptFilteringConfig *TranscriptFilteringConfig `json:"transcript_filtering_config,omitempty"`

	// TranslationConfig configures real-time translation to one or more
	// target languages.
	TranslationConfig *TranslationConfig `json:"translation_config,omitempty"`

	// AudioEventsConfig configures detection of audio events such as
	// music, laughter, or applause.
	AudioEventsConfig *AudioEventsConfig `json:"audio_events_config,omitempty"`
}

// ConversationConfig holds conversation-specific settings for the real-time API.
type ConversationConfig struct {
	// EndOfUtteranceSilenceTrigger is the duration of silence in seconds
	// that triggers an end-of-utterance event.
	EndOfUtteranceSilenceTrigger float64 `json:"end_of_utterance_silence_trigger,omitempty"`
}

// StartRecognitionMessage is the first message sent by the client to begin
// a real-time transcription session. It specifies the audio format and
// transcription configuration.
type StartRecognitionMessage struct {
	// Message is the message type identifier, always "StartRecognition".
	Message string `json:"message"`

	// AudioFormat describes the format of the audio that will be sent.
	AudioFormat AudioFormat `json:"audio_format"`

	// TranscriptionConfig contains the transcription settings for the session.
	TranscriptionConfig RTTranscriptionConfig `json:"transcription_config"`
}

// EndOfStreamMessage is sent by the client to signal that no more audio
// data will be sent. The server will finish processing and respond with
// an EndOfTranscript message.
type EndOfStreamMessage struct {
	// Message is the message type identifier, always "EndOfStream".
	Message string `json:"message"`

	// LastSeqNo is the sequence number of the last audio chunk sent.
	LastSeqNo int `json:"last_seq_no"`
}

// ForceEndOfUtteranceMessage is sent by the client to force the server
// to finalize the current utterance and emit an EndOfUtterance event.
type ForceEndOfUtteranceMessage struct {
	// Message is the message type identifier, always "ForceEndOfUtterance".
	Message string `json:"message"`

	// Channel optionally specifies which audio channel to force the
	// end of utterance on.
	Channel string `json:"channel,omitempty"`
}

// SetRecognitionConfigMessage is sent by the client to update the
// transcription configuration mid-session without restarting recognition.
type SetRecognitionConfigMessage struct {
	// Message is the message type identifier, always "SetRecognitionConfig".
	Message string `json:"message"`

	// TranscriptionConfig contains the updated transcription settings.
	TranscriptionConfig RTTranscriptionConfig `json:"transcription_config"`
}

// RecognitionStartedMessage is sent by the server to confirm that
// recognition has started and the server is ready to receive audio data.
type RecognitionStartedMessage struct {
	// Message is the message type identifier, always "RecognitionStarted".
	Message string `json:"message"`

	// ID is the unique session identifier assigned by the server.
	ID string `json:"id"`

	// LanguagePackInfo contains details about the language pack being used.
	LanguagePackInfo LanguagePackInfo `json:"language_pack_info"`
}

// LanguagePackInfo describes the language pack used for a real-time
// transcription session.
type LanguagePackInfo struct {
	// LanguageDescription is the human-readable name of the language
	// (e.g. "English").
	LanguageDescription string `json:"language_description"`

	// WordDelimiter is the character used to delimit words in the language
	// (e.g. " " for space-delimited languages).
	WordDelimiter string `json:"word_delimiter"`

	// WritingDirection is the writing direction of the language
	// (e.g. "left-to-right").
	WritingDirection string `json:"writing_direction"`
}

// AudioAddedMessage is sent by the server to acknowledge receipt of an
// audio chunk. It contains the sequence number of the acknowledged chunk.
type AudioAddedMessage struct {
	// Message is the message type identifier, always "AudioAdded".
	Message string `json:"message"`

	// SeqNo is the sequence number of the audio chunk that was acknowledged.
	SeqNo int `json:"seq_no"`
}

// TranscriptMessage is sent by the server with transcript results. The
// Message field distinguishes between final transcripts ("AddTranscript")
// and partial transcripts ("AddPartialTranscript").
type TranscriptMessage struct {
	// Message is the message type identifier ("AddTranscript" or "AddPartialTranscript").
	Message string `json:"message"`

	// Format is the response format version (e.g. "2.9").
	Format string `json:"format"`

	// Metadata contains timing information for this transcript segment.
	Metadata TranscriptMetadata `json:"metadata"`

	// Transcript is the concatenated text of all results in this message.
	Transcript string `json:"transcript"`

	// Results contains the individual transcript items (words, punctuation, etc.).
	Results []ResultItem `json:"results"`

	// Channel is the audio channel identifier for multi-channel audio.
	Channel string `json:"channel,omitempty"`
}

// TranscriptMetadata contains timing information for a real-time transcript
// or end-of-utterance message.
type TranscriptMetadata struct {
	// StartTime is the start time of the segment in seconds from the
	// beginning of the audio stream.
	StartTime float64 `json:"start_time"`

	// EndTime is the end time of the segment in seconds from the
	// beginning of the audio stream.
	EndTime float64 `json:"end_time"`
}

// TranslationMessage is sent by the server with translated transcript
// results when translation is enabled.
type TranslationMessage struct {
	// Message is the message type identifier, always "AddTranslation".
	Message string `json:"message"`

	// Format is the response format version (e.g. "2.9").
	Format string `json:"format"`

	// Language is the target language code for this translation.
	Language string `json:"language"`

	// Results contains the translated segments.
	Results []TranslationSegment `json:"results"`
}

// EndOfUtteranceMessage is sent by the server when a natural pause or
// silence boundary is detected, marking the end of an utterance.
type EndOfUtteranceMessage struct {
	// Message is the message type identifier, always "EndOfUtterance".
	Message string `json:"message"`

	// Metadata contains timing information for the completed utterance.
	Metadata TranscriptMetadata `json:"metadata"`

	// Channel is the audio channel identifier for multi-channel audio.
	Channel string `json:"channel,omitempty"`
}

// EndOfTranscriptMessage is sent by the server after all audio has been
// processed, in response to the client's EndOfStream message.
type EndOfTranscriptMessage struct {
	// Message is the message type identifier, always "EndOfTranscript".
	Message string `json:"message"`
}

// AudioEventMessage is sent by the server when an audio event (such as
// music, laughter, or applause) is detected in the audio stream.
type AudioEventMessage struct {
	// Message is the message type identifier, always "AddAudioEvent".
	Message string `json:"message"`

	// Event contains the details of the detected audio event.
	Event AudioEvent `json:"event"`
}

// InfoMessage is sent by the server to provide informational messages
// about the session, such as quality metrics, usage statistics, or
// model information.
type InfoMessage struct {
	// Message is the message type identifier, always "Info".
	Message string `json:"message"`

	// Type is the info message subtype (e.g. "recognition_quality",
	// "model_redirect", "usage").
	Type string `json:"type"`

	// Quality is the recognition quality indicator (e.g. "good", "bad").
	Quality string `json:"quality,omitempty"`

	// Reason is a human-readable explanation of the info message.
	Reason string `json:"reason,omitempty"`

	// Code is the numeric info code.
	Code int `json:"code,omitempty"`

	// SeqNo is the relevant audio sequence number.
	SeqNo int `json:"seq_no,omitempty"`

	// Usage is the current usage count (e.g. seconds processed).
	Usage int `json:"usage,omitempty"`

	// Quota is the remaining usage quota.
	Quota int `json:"quota,omitempty"`
}

// WarningMessage is sent by the server to indicate non-fatal issues
// during the transcription session, such as approaching duration limits.
type WarningMessage struct {
	// Message is the message type identifier, always "Warning".
	Message string `json:"message"`

	// Type is the warning subtype (e.g. "duration_limit_exceeded").
	Type string `json:"type"`

	// Reason is a human-readable explanation of the warning.
	Reason string `json:"reason,omitempty"`

	// Code is the numeric warning code.
	Code int `json:"code,omitempty"`

	// DurationLimit is the maximum allowed duration in seconds when the
	// warning is about a duration limit.
	DurationLimit float64 `json:"duration_limit,omitempty"`
}

// ErrorMessage is sent by the server to indicate a fatal error that
// will cause the session to close.
type ErrorMessage struct {
	// Message is the message type identifier, always "Error".
	Message string `json:"message"`

	// Type is the error subtype (e.g. "invalid_message", "not_authorised").
	Type string `json:"type"`

	// Reason is a human-readable explanation of the error.
	Reason string `json:"reason,omitempty"`

	// Code is the numeric error code.
	Code int `json:"code,omitempty"`
}
