package models

import (
	"encoding/json"
	"reflect"
	"testing"
)

// buildFullConfig returns a BatchJobConfig with every sub-config populated.
func buildFullConfig() BatchJobConfig {
	return BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: TranscriptionConfig{
			Language:       "en",
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
			Domain:         "finance",
			OutputLocale:   "en-US",
			AdditionalVocab: []AdditionalVocabItem{
				{Content: "Speechmatics", SoundsLike: []string{"speech matics", "speach matics"}},
				{Content: "gopher"},
			},
			EnableEntities: true,
			PunctuationOverrides: &PunctuationOverrides{
				Sensitivity:    0.8,
				PermittedMarks: []string{".", ",", "?"},
			},
			SpeakerDiarizationConfig: &SpeakerDiarizationConfig{
				SpeakerSensitivity:   0.6,
				PreferCurrentSpeaker: true,
			},
			ChannelDiarizationLabels: []ChannelDiarizationLabel{
				{Channel: 0, Label: "Agent"},
				{Channel: 1, Label: "Caller"},
			},
		},
		SentimentAnalysisConfig: &SentimentAnalysisConfig{},
		SummarizationConfig: &SummarizationConfig{
			ContentType:   "informative",
			SummaryLength: "brief",
			SummaryType:   "bullets",
		},
		AutoChaptersConfig: &AutoChaptersConfig{},
		TopicDetectionConfig: &TopicDetectionConfig{
			Topics: []string{"technology", "finance"},
		},
		TranslationConfig: &TranslationConfig{
			TargetLanguages: []string{"fr", "de"},
			EnablePartials:  true,
		},
		LanguageIdentificationConfig: &LanguageIdentificationConfig{
			ExpectedLanguages:   []string{"en", "fr", "de"},
			LowConfidenceAction: "allow",
			DefaultLanguage:     "en",
		},
		AudioEventsConfig: &AudioEventsConfig{
			Types: []string{"laughter", "applause"},
		},
		AudioFilteringConfig: &AudioFilteringConfig{
			VolumeThreshold: 10,
		},
		TranscriptFilteringConfig: &TranscriptFilteringConfig{
			RemoveDisfluencies: true,
			Replacements: []Replacement{
				{Pattern: "\\buh\\b", Replacement: ""},
				{Pattern: "\\bum\\b", Replacement: ""},
			},
		},
		FetchData: &FetchData{
			URL:         "https://example.com/audio.wav",
			AuthHeaders: []string{"Authorization: Bearer abc123"},
		},
		NotificationConfig: []NotificationEntry{
			{
				URL:         "https://example.com/webhook",
				Contents:    []string{"transcript"},
				Method:      "post",
				AuthHeaders: []string{"X-API-Key: secret"},
			},
		},
		Tracking: &Tracking{
			Title:     "Test Job",
			Reference: "ref-001",
			Tags:      []string{"test", "ci"},
			Details:   map[string]interface{}{"env": "staging", "priority": float64(1)},
		},
		SRTOverrides: &SRTOverrides{
			MaxLineLength: 42,
			MaxLines:      2,
		},
	}
}

// TestFullConfigRoundTrip verifies that a fully populated BatchJobConfig
// survives JSON marshal/unmarshal without data loss.
func TestFullConfigRoundTrip(t *testing.T) {
	original := buildFullConfig()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded BatchJobConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(original, decoded) {
		t.Errorf("Round-trip mismatch.\nOriginal: %+v\nDecoded:  %+v", original, decoded)
	}
}

// TestFullConfigJSONKeys verifies that every expected top-level and nested key
// appears in the serialized JSON for a fully populated config.
func TestFullConfigJSONKeys(t *testing.T) {
	cfg := buildFullConfig()

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal to map failed: %v", err)
	}

	expectedKeys := []string{
		"type",
		"transcription_config",
		"sentiment_analysis_config",
		"summarization_config",
		"auto_chapters_config",
		"topic_detection_config",
		"translation_config",
		"language_identification_config",
		"audio_events_config",
		"audio_filtering_config",
		"transcript_filtering_config",
		"fetch_data",
		"notification_config",
		"tracking",
		"srt_overrides",
	}

	for _, key := range expectedKeys {
		if _, ok := raw[key]; !ok {
			t.Errorf("Expected key %q missing from JSON output", key)
		}
	}
}

// TestSentimentAnalysisConfigSerializesToEmptyObject verifies that an empty
// SentimentAnalysisConfig serializes to {} in JSON.
func TestSentimentAnalysisConfigSerializesToEmptyObject(t *testing.T) {
	cfg := SentimentAnalysisConfig{}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("Expected {}, got %s", string(data))
	}
}

// TestAutoChaptersConfigSerializesToEmptyObject verifies that an empty
// AutoChaptersConfig serializes to {} in JSON.
func TestAutoChaptersConfigSerializesToEmptyObject(t *testing.T) {
	cfg := AutoChaptersConfig{}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("Expected {}, got %s", string(data))
	}
}

// TestNilPointerFieldsOmitted verifies that nil pointer sub-configs are
// omitted from the serialized JSON output.
func TestNilPointerFieldsOmitted(t *testing.T) {
	cfg := BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: TranscriptionConfig{
			Language: "en",
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal to map failed: %v", err)
	}

	omittedKeys := []string{
		"sentiment_analysis_config",
		"summarization_config",
		"auto_chapters_config",
		"topic_detection_config",
		"translation_config",
		"language_identification_config",
		"audio_events_config",
		"audio_filtering_config",
		"transcript_filtering_config",
		"fetch_data",
		"notification_config",
		"tracking",
		"srt_overrides",
	}

	for _, key := range omittedKeys {
		if _, ok := raw[key]; ok {
			t.Errorf("Key %q should be omitted when nil, but was present", key)
		}
	}

	// type and transcription_config must still be present
	requiredKeys := []string{"type", "transcription_config"}
	for _, key := range requiredKeys {
		if _, ok := raw[key]; !ok {
			t.Errorf("Required key %q is missing from minimal config", key)
		}
	}
}

// TestMinimalConfig verifies that a config with only the required fields
// (type and language) serializes and deserializes correctly.
func TestMinimalConfig(t *testing.T) {
	cfg := BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: TranscriptionConfig{
			Language: "en",
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded BatchJobConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if decoded.Type != "transcription" {
		t.Errorf("Expected type %q, got %q", "transcription", decoded.Type)
	}
	if decoded.TranscriptionConfig.Language != "en" {
		t.Errorf("Expected language %q, got %q", "en", decoded.TranscriptionConfig.Language)
	}

	// All optional sub-configs should be nil/zero
	if decoded.SentimentAnalysisConfig != nil {
		t.Error("SentimentAnalysisConfig should be nil for minimal config")
	}
	if decoded.SummarizationConfig != nil {
		t.Error("SummarizationConfig should be nil for minimal config")
	}
	if decoded.AutoChaptersConfig != nil {
		t.Error("AutoChaptersConfig should be nil for minimal config")
	}
	if decoded.TopicDetectionConfig != nil {
		t.Error("TopicDetectionConfig should be nil for minimal config")
	}
	if decoded.TranslationConfig != nil {
		t.Error("TranslationConfig should be nil for minimal config")
	}
	if decoded.LanguageIdentificationConfig != nil {
		t.Error("LanguageIdentificationConfig should be nil for minimal config")
	}
	if decoded.AudioEventsConfig != nil {
		t.Error("AudioEventsConfig should be nil for minimal config")
	}
	if decoded.AudioFilteringConfig != nil {
		t.Error("AudioFilteringConfig should be nil for minimal config")
	}
	if decoded.TranscriptFilteringConfig != nil {
		t.Error("TranscriptFilteringConfig should be nil for minimal config")
	}
	if decoded.FetchData != nil {
		t.Error("FetchData should be nil for minimal config")
	}
	if decoded.NotificationConfig != nil {
		t.Error("NotificationConfig should be nil for minimal config")
	}
	if decoded.Tracking != nil {
		t.Error("Tracking should be nil for minimal config")
	}
	if decoded.SRTOverrides != nil {
		t.Error("SRTOverrides should be nil for minimal config")
	}
}

// TestAdditionalVocabRoundTrip verifies that additional vocabulary items with
// and without SoundsLike hints survive a round-trip.
func TestAdditionalVocabRoundTrip(t *testing.T) {
	items := []AdditionalVocabItem{
		{Content: "Kubernetes", SoundsLike: []string{"koo-ber-net-ees"}},
		{Content: "gRPC"},
	}

	data, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded []AdditionalVocabItem
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(items, decoded) {
		t.Errorf("Round-trip mismatch.\nOriginal: %+v\nDecoded:  %+v", items, decoded)
	}
}

// TestTrackingDetailsRoundTrip verifies that the arbitrary Details map
// in Tracking survives round-trip serialization.
func TestTrackingDetailsRoundTrip(t *testing.T) {
	tracking := Tracking{
		Title:     "My Job",
		Reference: "ref-123",
		Tags:      []string{"production"},
		Details: map[string]interface{}{
			"department": "engineering",
			"cost":       float64(42.5),
			"urgent":     true,
		},
	}

	data, err := json.Marshal(tracking)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded Tracking
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(tracking, decoded) {
		t.Errorf("Round-trip mismatch.\nOriginal: %+v\nDecoded:  %+v", tracking, decoded)
	}
}

// TestTranscriptionConfigJSONFieldNames verifies the exact JSON field names
// produced by TranscriptionConfig serialization.
func TestTranscriptionConfigJSONFieldNames(t *testing.T) {
	cfg := TranscriptionConfig{
		Language:       "en",
		OperatingPoint: "enhanced",
		Diarization:    "speaker",
		Domain:         "finance",
		OutputLocale:   "en-US",
		EnableEntities: true,
		AdditionalVocab: []AdditionalVocabItem{
			{Content: "test"},
		},
		PunctuationOverrides: &PunctuationOverrides{
			Sensitivity: 0.5,
		},
		SpeakerDiarizationConfig: &SpeakerDiarizationConfig{
			SpeakerSensitivity: 0.7,
		},
		ChannelDiarizationLabels: []ChannelDiarizationLabel{
			{Channel: 0, Label: "Left"},
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal to map failed: %v", err)
	}

	expected := []string{
		"language",
		"operating_point",
		"diarization",
		"domain",
		"output_locale",
		"additional_vocab",
		"enable_entities",
		"punctuation_overrides",
		"speaker_diarization_config",
		"channel_diarization_labels",
	}

	for _, key := range expected {
		if _, ok := raw[key]; !ok {
			t.Errorf("Expected JSON key %q not found in TranscriptionConfig output", key)
		}
	}
}

// TestSentimentAnalysisInBatchConfig verifies that an empty SentimentAnalysisConfig
// appears as an empty object in the full BatchJobConfig JSON.
func TestSentimentAnalysisInBatchConfig(t *testing.T) {
	cfg := BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: TranscriptionConfig{
			Language: "en",
		},
		SentimentAnalysisConfig: &SentimentAnalysisConfig{},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal to map failed: %v", err)
	}

	sentimentRaw, ok := raw["sentiment_analysis_config"]
	if !ok {
		t.Fatal("sentiment_analysis_config key missing from JSON")
	}

	if string(sentimentRaw) != "{}" {
		t.Errorf("Expected sentiment_analysis_config to be {}, got %s", string(sentimentRaw))
	}
}

// TestReplacementRoundTrip verifies that transcript filtering replacements
// survive serialization.
func TestReplacementRoundTrip(t *testing.T) {
	cfg := TranscriptFilteringConfig{
		RemoveDisfluencies: true,
		Replacements: []Replacement{
			{Pattern: "\\buh\\b", Replacement: ""},
			{Pattern: "credit card \\d+", Replacement: "[REDACTED]"},
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded TranscriptFilteringConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(cfg, decoded) {
		t.Errorf("Round-trip mismatch.\nOriginal: %+v\nDecoded:  %+v", cfg, decoded)
	}
}

// TestNotificationConfigRoundTrip verifies that a notification entry list
// survives serialization round-trip.
func TestNotificationConfigRoundTrip(t *testing.T) {
	entries := []NotificationEntry{
		{
			URL:         "https://example.com/hook1",
			Contents:    []string{"transcript", "summary"},
			Method:      "post",
			AuthHeaders: []string{"Authorization: Bearer token1"},
		},
		{
			URL:    "https://example.com/hook2",
			Method: "put",
		},
	}

	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded []NotificationEntry
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(entries, decoded) {
		t.Errorf("Round-trip mismatch.\nOriginal: %+v\nDecoded:  %+v", entries, decoded)
	}
}

// TestUnmarshalFromRawJSON verifies that a realistic JSON payload from the
// Speechmatics API can be deserialized into BatchJobConfig correctly.
func TestUnmarshalFromRawJSON(t *testing.T) {
	raw := `{
		"type": "transcription",
		"transcription_config": {
			"language": "en",
			"operating_point": "enhanced",
			"diarization": "speaker",
			"additional_vocab": [
				{"content": "Speechmatics", "sounds_like": ["speech matics"]}
			]
		},
		"sentiment_analysis_config": {},
		"auto_chapters_config": {},
		"fetch_data": {
			"url": "https://storage.example.com/audio.wav"
		},
		"tracking": {
			"title": "Customer call",
			"tags": ["support", "q4"]
		}
	}`

	var cfg BatchJobConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if cfg.Type != "transcription" {
		t.Errorf("Expected type %q, got %q", "transcription", cfg.Type)
	}
	if cfg.TranscriptionConfig.Language != "en" {
		t.Errorf("Expected language %q, got %q", "en", cfg.TranscriptionConfig.Language)
	}
	if cfg.TranscriptionConfig.OperatingPoint != "enhanced" {
		t.Errorf("Expected operating_point %q, got %q", "enhanced", cfg.TranscriptionConfig.OperatingPoint)
	}
	if cfg.TranscriptionConfig.Diarization != "speaker" {
		t.Errorf("Expected diarization %q, got %q", "speaker", cfg.TranscriptionConfig.Diarization)
	}
	if len(cfg.TranscriptionConfig.AdditionalVocab) != 1 {
		t.Fatalf("Expected 1 vocab item, got %d", len(cfg.TranscriptionConfig.AdditionalVocab))
	}
	if cfg.TranscriptionConfig.AdditionalVocab[0].Content != "Speechmatics" {
		t.Errorf("Expected vocab content %q, got %q", "Speechmatics", cfg.TranscriptionConfig.AdditionalVocab[0].Content)
	}
	if cfg.SentimentAnalysisConfig == nil {
		t.Error("SentimentAnalysisConfig should not be nil")
	}
	if cfg.AutoChaptersConfig == nil {
		t.Error("AutoChaptersConfig should not be nil")
	}
	if cfg.FetchData == nil {
		t.Fatal("FetchData should not be nil")
	}
	if cfg.FetchData.URL != "https://storage.example.com/audio.wav" {
		t.Errorf("Expected fetch_data URL %q, got %q", "https://storage.example.com/audio.wav", cfg.FetchData.URL)
	}
	if cfg.Tracking == nil {
		t.Fatal("Tracking should not be nil")
	}
	if cfg.Tracking.Title != "Customer call" {
		t.Errorf("Expected tracking title %q, got %q", "Customer call", cfg.Tracking.Title)
	}
	if len(cfg.Tracking.Tags) != 2 || cfg.Tracking.Tags[0] != "support" || cfg.Tracking.Tags[1] != "q4" {
		t.Errorf("Expected tracking tags [support q4], got %v", cfg.Tracking.Tags)
	}

	// Fields not in the JSON should be nil
	if cfg.SummarizationConfig != nil {
		t.Error("SummarizationConfig should be nil when not in JSON")
	}
	if cfg.TranslationConfig != nil {
		t.Error("TranslationConfig should be nil when not in JSON")
	}
}
