package main

import (
	"strings"
	"testing"

	"github.com/jsgoecke/speechmatics-go/models"
	"github.com/spf13/cobra"
)

// TestExtractTranscript verifies that extractTranscript correctly joins
// Alternative.Content from ResultItems and falls back to the Transcript field.
func TestExtractTranscript(t *testing.T) {
	tests := []struct {
		name string
		msg  models.TranscriptMessage
		want string
	}{
		{
			name: "single result with one alternative",
			msg: models.TranscriptMessage{
				Results: []models.ResultItem{
					{
						Alternatives: []models.Alternative{
							{Content: "hello", Confidence: 0.99},
						},
					},
				},
			},
			want: "hello",
		},
		{
			name: "multiple results joined with space",
			msg: models.TranscriptMessage{
				Results: []models.ResultItem{
					{
						Alternatives: []models.Alternative{
							{Content: "hello", Confidence: 0.99},
						},
					},
					{
						Alternatives: []models.Alternative{
							{Content: "world", Confidence: 0.95},
						},
					},
				},
			},
			want: "hello world",
		},
		{
			name: "uses first alternative only",
			msg: models.TranscriptMessage{
				Results: []models.ResultItem{
					{
						Alternatives: []models.Alternative{
							{Content: "primary", Confidence: 0.99},
							{Content: "secondary", Confidence: 0.80},
						},
					},
				},
			},
			want: "primary",
		},
		{
			name: "empty results falls back to Transcript field",
			msg: models.TranscriptMessage{
				Transcript: "fallback text",
				Results:    []models.ResultItem{},
			},
			want: "fallback text",
		},
		{
			name: "nil results falls back to Transcript field",
			msg: models.TranscriptMessage{
				Transcript: "nil fallback",
			},
			want: "nil fallback",
		},
		{
			name: "empty alternatives falls back to Transcript field",
			msg: models.TranscriptMessage{
				Transcript: "alt fallback",
				Results: []models.ResultItem{
					{Alternatives: []models.Alternative{}},
				},
			},
			want: "alt fallback",
		},
		{
			name: "alternative with empty content is skipped",
			msg: models.TranscriptMessage{
				Transcript: "content fallback",
				Results: []models.ResultItem{
					{
						Alternatives: []models.Alternative{
							{Content: "", Confidence: 0.99},
						},
					},
				},
			},
			want: "content fallback",
		},
		{
			name: "mix of populated and empty alternatives",
			msg: models.TranscriptMessage{
				Transcript: "should not use this",
				Results: []models.ResultItem{
					{
						Alternatives: []models.Alternative{
							{Content: "word1", Confidence: 0.99},
						},
					},
					{
						Alternatives: []models.Alternative{
							{Content: "", Confidence: 0.50},
						},
					},
					{
						Alternatives: []models.Alternative{
							{Content: "word3", Confidence: 0.90},
						},
					},
				},
			},
			want: "word1 word3",
		},
		{
			name: "completely empty message returns empty string",
			msg:  models.TranscriptMessage{},
			want: "",
		},
		{
			name: "three results produce space-separated string",
			msg: models.TranscriptMessage{
				Results: []models.ResultItem{
					{Alternatives: []models.Alternative{{Content: "the"}}},
					{Alternatives: []models.Alternative{{Content: "quick"}}},
					{Alternatives: []models.Alternative{{Content: "fox"}}},
				},
			},
			want: "the quick fox",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractTranscript(tt.msg)
			if got != tt.want {
				t.Errorf("extractTranscript() = %q, want %q", got, tt.want)
			}
		})
	}
}

// newTestRTCommand creates a cobra.Command with the same flags as
// rtTranscribeCmd for testing buildRTConfig. This avoids depending on
// the global init() registration order.
func newTestRTCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "test-rt",
	}
	f := cmd.Flags()

	// Audio source flags.
	f.String("audio-file", "", "")
	f.String("language", "", "")
	f.String("encoding", "", "")
	f.Int("sample-rate", 0, "")
	f.String("audio-type", "raw", "")
	f.Int("chunk-size", 8192, "")

	// Transcription flags.
	f.Bool("partials", false, "")
	f.String("operating-point", "", "")
	f.String("diarization", "", "")
	f.String("domain", "", "")
	f.String("output-locale", "", "")
	f.Float64("max-delay", 0, "")
	f.String("max-delay-mode", "", "")
	f.Bool("enable-entities", false, "")
	f.StringSlice("additional-vocab", nil, "")

	// Translation flags.
	f.StringSlice("translate", nil, "")

	// Audio events flags.
	f.Bool("audio-events", false, "")
	f.StringSlice("audio-event-types", nil, "")

	// Conversation flags.
	f.Float64("end-of-utterance-silence", 0, "")

	return cmd
}

// TestBuildRTConfig verifies that buildRTConfig correctly maps cobra command
// flags to the RTTranscriptionConfig struct fields.
func TestBuildRTConfig(t *testing.T) {
	tests := []struct {
		name   string
		flags  map[string]string
		verify func(t *testing.T, cfg models.RTTranscriptionConfig)
	}{
		{
			name:  "all defaults produce empty config",
			flags: map[string]string{},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.OperatingPoint != "" {
					t.Errorf("OperatingPoint: expected empty, got %q", cfg.OperatingPoint)
				}
				if cfg.Diarization != "" {
					t.Errorf("Diarization: expected empty, got %q", cfg.Diarization)
				}
				if cfg.Domain != "" {
					t.Errorf("Domain: expected empty, got %q", cfg.Domain)
				}
				if cfg.OutputLocale != "" {
					t.Errorf("OutputLocale: expected empty, got %q", cfg.OutputLocale)
				}
				if cfg.MaxDelay != 0 {
					t.Errorf("MaxDelay: expected 0, got %v", cfg.MaxDelay)
				}
				if cfg.MaxDelayMode != "" {
					t.Errorf("MaxDelayMode: expected empty, got %q", cfg.MaxDelayMode)
				}
				if cfg.EnablePartials {
					t.Error("EnablePartials: expected false")
				}
				if cfg.EnableEntities {
					t.Error("EnableEntities: expected false")
				}
				if cfg.AdditionalVocab != nil {
					t.Errorf("AdditionalVocab: expected nil, got %v", cfg.AdditionalVocab)
				}
				if cfg.TranslationConfig != nil {
					t.Error("TranslationConfig: expected nil")
				}
				if cfg.AudioEventsConfig != nil {
					t.Error("AudioEventsConfig: expected nil")
				}
				if cfg.ConversationConfig != nil {
					t.Error("ConversationConfig: expected nil")
				}
				// Language is NOT set by buildRTConfig.
				if cfg.Language != "" {
					t.Errorf("Language: expected empty (not set by buildRTConfig), got %q", cfg.Language)
				}
			},
		},
		{
			name: "operating point set to enhanced",
			flags: map[string]string{
				"operating-point": "enhanced",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.OperatingPoint != "enhanced" {
					t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", cfg.OperatingPoint)
				}
			},
		},
		{
			name: "diarization set to speaker",
			flags: map[string]string{
				"diarization": "speaker",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.Diarization != "speaker" {
					t.Errorf("Diarization: expected %q, got %q", "speaker", cfg.Diarization)
				}
			},
		},
		{
			name: "domain set to finance",
			flags: map[string]string{
				"domain": "finance",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.Domain != "finance" {
					t.Errorf("Domain: expected %q, got %q", "finance", cfg.Domain)
				}
			},
		},
		{
			name: "output locale set",
			flags: map[string]string{
				"output-locale": "en-US",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.OutputLocale != "en-US" {
					t.Errorf("OutputLocale: expected %q, got %q", "en-US", cfg.OutputLocale)
				}
			},
		},
		{
			name: "max delay and mode set",
			flags: map[string]string{
				"max-delay":      "2.5",
				"max-delay-mode": "flexible",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.MaxDelay != 2.5 {
					t.Errorf("MaxDelay: expected %v, got %v", 2.5, cfg.MaxDelay)
				}
				if cfg.MaxDelayMode != "flexible" {
					t.Errorf("MaxDelayMode: expected %q, got %q", "flexible", cfg.MaxDelayMode)
				}
			},
		},
		{
			name: "partials enabled",
			flags: map[string]string{
				"partials": "true",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if !cfg.EnablePartials {
					t.Error("EnablePartials: expected true")
				}
			},
		},
		{
			name: "entities enabled",
			flags: map[string]string{
				"enable-entities": "true",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if !cfg.EnableEntities {
					t.Error("EnableEntities: expected true")
				}
			},
		},
		{
			name: "additional vocab without hints",
			flags: map[string]string{
				"additional-vocab": "Speechmatics,kubernetes",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if len(cfg.AdditionalVocab) != 2 {
					t.Fatalf("AdditionalVocab: expected 2 items, got %d", len(cfg.AdditionalVocab))
				}
				if cfg.AdditionalVocab[0].Content != "Speechmatics" {
					t.Errorf("AdditionalVocab[0].Content: expected %q, got %q", "Speechmatics", cfg.AdditionalVocab[0].Content)
				}
				if cfg.AdditionalVocab[0].SoundsLike != nil {
					t.Errorf("AdditionalVocab[0].SoundsLike: expected nil, got %v", cfg.AdditionalVocab[0].SoundsLike)
				}
				if cfg.AdditionalVocab[1].Content != "kubernetes" {
					t.Errorf("AdditionalVocab[1].Content: expected %q, got %q", "kubernetes", cfg.AdditionalVocab[1].Content)
				}
			},
		},
		{
			name: "additional vocab with single sounds-like hint",
			flags: map[string]string{
				"additional-vocab": "gnocchi:nyoki",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if len(cfg.AdditionalVocab) != 1 {
					t.Fatalf("AdditionalVocab: expected 1 item, got %d", len(cfg.AdditionalVocab))
				}
				v := cfg.AdditionalVocab[0]
				if v.Content != "gnocchi" {
					t.Errorf("Content: expected %q, got %q", "gnocchi", v.Content)
				}
				if len(v.SoundsLike) != 1 {
					t.Fatalf("SoundsLike: expected 1 hint, got %d", len(v.SoundsLike))
				}
				if v.SoundsLike[0] != "nyoki" {
					t.Errorf("SoundsLike[0]: expected %q, got %q", "nyoki", v.SoundsLike[0])
				}
			},
		},
		{
			// StringSlice splits on commas, so "word:hint1,hint2" becomes two
			// items: "word:hint1" and "hint2". To pass multiple sounds-like
			// hints via StringSlice, each vocab entry should be a separate
			// invocation. This test verifies the actual parsing behavior.
			name: "additional vocab comma splits into separate items",
			flags: map[string]string{
				"additional-vocab": "gnocchi:nyoki,nochi",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				// StringSlice splits on comma, so we get two items:
				// "gnocchi:nyoki" and "nochi".
				if len(cfg.AdditionalVocab) != 2 {
					t.Fatalf("AdditionalVocab: expected 2 items (comma-split), got %d", len(cfg.AdditionalVocab))
				}
				// First item has content "gnocchi" with hint "nyoki".
				if cfg.AdditionalVocab[0].Content != "gnocchi" {
					t.Errorf("AdditionalVocab[0].Content: expected %q, got %q", "gnocchi", cfg.AdditionalVocab[0].Content)
				}
				if len(cfg.AdditionalVocab[0].SoundsLike) != 1 || cfg.AdditionalVocab[0].SoundsLike[0] != "nyoki" {
					t.Errorf("AdditionalVocab[0].SoundsLike: expected [nyoki], got %v", cfg.AdditionalVocab[0].SoundsLike)
				}
				// Second item has content "nochi" with no hints.
				if cfg.AdditionalVocab[1].Content != "nochi" {
					t.Errorf("AdditionalVocab[1].Content: expected %q, got %q", "nochi", cfg.AdditionalVocab[1].Content)
				}
				if cfg.AdditionalVocab[1].SoundsLike != nil {
					t.Errorf("AdditionalVocab[1].SoundsLike: expected nil, got %v", cfg.AdditionalVocab[1].SoundsLike)
				}
			},
		},
		{
			name: "translation config with target languages",
			flags: map[string]string{
				"translate": "es,fr,de",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.TranslationConfig == nil {
					t.Fatal("TranslationConfig: expected non-nil")
				}
				langs := cfg.TranslationConfig.TargetLanguages
				if len(langs) != 3 {
					t.Fatalf("TargetLanguages: expected 3, got %d", len(langs))
				}
				expected := []string{"es", "fr", "de"}
				for i, want := range expected {
					if langs[i] != want {
						t.Errorf("TargetLanguages[%d]: expected %q, got %q", i, want, langs[i])
					}
				}
			},
		},
		{
			name: "audio events enabled without specific types",
			flags: map[string]string{
				"audio-events": "true",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.AudioEventsConfig == nil {
					t.Fatal("AudioEventsConfig: expected non-nil")
				}
				if cfg.AudioEventsConfig.Types != nil {
					t.Errorf("Types: expected nil, got %v", cfg.AudioEventsConfig.Types)
				}
			},
		},
		{
			name: "audio events enabled with specific types",
			flags: map[string]string{
				"audio-events":     "true",
				"audio-event-types": "laughter,music,applause",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.AudioEventsConfig == nil {
					t.Fatal("AudioEventsConfig: expected non-nil")
				}
				types := cfg.AudioEventsConfig.Types
				if len(types) != 3 {
					t.Fatalf("Types: expected 3, got %d", len(types))
				}
				expected := []string{"laughter", "music", "applause"}
				for i, want := range expected {
					if types[i] != want {
						t.Errorf("Types[%d]: expected %q, got %q", i, want, types[i])
					}
				}
			},
		},
		{
			name: "audio event types without audio-events flag are ignored",
			flags: map[string]string{
				"audio-event-types": "laughter",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.AudioEventsConfig != nil {
					t.Error("AudioEventsConfig: expected nil when audio-events is false")
				}
			},
		},
		{
			name: "conversation config with end-of-utterance silence",
			flags: map[string]string{
				"end-of-utterance-silence": "1.5",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.ConversationConfig == nil {
					t.Fatal("ConversationConfig: expected non-nil")
				}
				if cfg.ConversationConfig.EndOfUtteranceSilenceTrigger != 1.5 {
					t.Errorf("EndOfUtteranceSilenceTrigger: expected %v, got %v",
						1.5, cfg.ConversationConfig.EndOfUtteranceSilenceTrigger)
				}
			},
		},
		{
			name: "zero end-of-utterance silence does not create config",
			flags: map[string]string{
				"end-of-utterance-silence": "0",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.ConversationConfig != nil {
					t.Error("ConversationConfig: expected nil when silence is 0")
				}
			},
		},
		{
			name: "all flags set simultaneously",
			flags: map[string]string{
				"operating-point":          "enhanced",
				"diarization":              "speaker",
				"domain":                   "finance",
				"output-locale":            "en-GB",
				"max-delay":                "3.0",
				"max-delay-mode":           "fixed",
				"partials":                 "true",
				"enable-entities":          "true",
				"additional-vocab":         "FTSE:footsie",
				"translate":                "de",
				"audio-events":             "true",
				"audio-event-types":        "music",
				"end-of-utterance-silence": "2.0",
			},
			verify: func(t *testing.T, cfg models.RTTranscriptionConfig) {
				if cfg.OperatingPoint != "enhanced" {
					t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", cfg.OperatingPoint)
				}
				if cfg.Diarization != "speaker" {
					t.Errorf("Diarization: expected %q, got %q", "speaker", cfg.Diarization)
				}
				if cfg.Domain != "finance" {
					t.Errorf("Domain: expected %q, got %q", "finance", cfg.Domain)
				}
				if cfg.OutputLocale != "en-GB" {
					t.Errorf("OutputLocale: expected %q, got %q", "en-GB", cfg.OutputLocale)
				}
				if cfg.MaxDelay != 3.0 {
					t.Errorf("MaxDelay: expected %v, got %v", 3.0, cfg.MaxDelay)
				}
				if cfg.MaxDelayMode != "fixed" {
					t.Errorf("MaxDelayMode: expected %q, got %q", "fixed", cfg.MaxDelayMode)
				}
				if !cfg.EnablePartials {
					t.Error("EnablePartials: expected true")
				}
				if !cfg.EnableEntities {
					t.Error("EnableEntities: expected true")
				}
				if len(cfg.AdditionalVocab) != 1 {
					t.Fatalf("AdditionalVocab: expected 1, got %d", len(cfg.AdditionalVocab))
				}
				if cfg.AdditionalVocab[0].Content != "FTSE" {
					t.Errorf("AdditionalVocab[0].Content: expected %q, got %q", "FTSE", cfg.AdditionalVocab[0].Content)
				}
				if len(cfg.AdditionalVocab[0].SoundsLike) != 1 || cfg.AdditionalVocab[0].SoundsLike[0] != "footsie" {
					t.Errorf("AdditionalVocab[0].SoundsLike: expected [footsie], got %v", cfg.AdditionalVocab[0].SoundsLike)
				}
				if cfg.TranslationConfig == nil {
					t.Fatal("TranslationConfig: expected non-nil")
				}
				if len(cfg.TranslationConfig.TargetLanguages) != 1 || cfg.TranslationConfig.TargetLanguages[0] != "de" {
					t.Errorf("TargetLanguages: expected [de], got %v", cfg.TranslationConfig.TargetLanguages)
				}
				if cfg.AudioEventsConfig == nil {
					t.Fatal("AudioEventsConfig: expected non-nil")
				}
				if len(cfg.AudioEventsConfig.Types) != 1 || cfg.AudioEventsConfig.Types[0] != "music" {
					t.Errorf("AudioEventsConfig.Types: expected [music], got %v", cfg.AudioEventsConfig.Types)
				}
				if cfg.ConversationConfig == nil {
					t.Fatal("ConversationConfig: expected non-nil")
				}
				if cfg.ConversationConfig.EndOfUtteranceSilenceTrigger != 2.0 {
					t.Errorf("EndOfUtteranceSilenceTrigger: expected %v, got %v",
						2.0, cfg.ConversationConfig.EndOfUtteranceSilenceTrigger)
				}
				// Language should still be empty since buildRTConfig does not set it.
				if cfg.Language != "" {
					t.Errorf("Language: expected empty, got %q", cfg.Language)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newTestRTCommand()
			for k, v := range tt.flags {
				if err := cmd.Flags().Set(k, v); err != nil {
					t.Fatalf("failed to set flag %q to %q: %v", k, v, err)
				}
			}
			cfg := buildRTConfig(cmd)
			tt.verify(t, cfg)
		})
	}
}

// TestRTTranscribeValidation tests that runRTTranscribe returns errors for
// missing required flags before attempting to connect to the API.
func TestRTTranscribeValidation(t *testing.T) {
	// Save and restore global flags that runRTTranscribe depends on.
	oldConfig := flagConfig
	oldAPIKey := flagAPIKey
	defer func() {
		flagConfig = oldConfig
		flagAPIKey = oldAPIKey
	}()

	// Point config to a non-existent directory so loadConfig returns an empty
	// config without touching the user's real config file.
	flagConfig = "/nonexistent/path/to/config.yaml"
	flagAPIKey = "test-key"

	tests := []struct {
		name      string
		flags     map[string]string
		wantErr   string
	}{
		{
			name:    "missing language flag returns error",
			flags:   map[string]string{},
			wantErr: "--language is required",
		},
		{
			name: "missing encoding with raw audio type returns error",
			flags: map[string]string{
				"language":   "en",
				"audio-type": "raw",
			},
			wantErr: "--encoding is required",
		},
		{
			name: "missing sample-rate with raw audio type returns error",
			flags: map[string]string{
				"language":   "en",
				"audio-type": "raw",
				"encoding":   "pcm_s16le",
			},
			wantErr: "--sample-rate is required",
		},
		{
			name: "file audio type does not require encoding or sample-rate",
			flags: map[string]string{
				"language":   "en",
				"audio-type": "file",
			},
			// With audio-type=file, validation passes. The error will come
			// from connecting to the real-time API (not from validation).
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newTestRTCommand()
			for k, v := range tt.flags {
				if err := cmd.Flags().Set(k, v); err != nil {
					t.Fatalf("failed to set flag %q to %q: %v", k, v, err)
				}
			}

			err := runRTTranscribe(cmd, nil)

			if tt.wantErr == "" {
				// We expect validation to pass. The function will fail later
				// when trying to connect. Just verify it is NOT a validation
				// error by checking that none of the validation messages appear.
				if err != nil {
					errStr := err.Error()
					if strings.Contains(errStr, "--language is required") ||
						strings.Contains(errStr, "--encoding is required") ||
						strings.Contains(errStr, "--sample-rate is required") {
						t.Errorf("unexpected validation error: %v", err)
					}
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

// TestRTCommandStructure verifies that the rt command and its transcribe
// subcommand are registered correctly on rootCmd with the expected flags.
func TestRTCommandStructure(t *testing.T) {
	t.Run("rt command exists on root", func(t *testing.T) {
		var found *cobra.Command
		for _, cmd := range rootCmd.Commands() {
			if cmd.Use == "rt" {
				found = cmd
				break
			}
		}
		if found == nil {
			t.Fatal("expected 'rt' command to be registered on rootCmd")
		}
		if found.Short == "" {
			t.Error("expected 'rt' command to have a non-empty Short description")
		}
	})

	t.Run("transcribe subcommand exists on rt", func(t *testing.T) {
		var found *cobra.Command
		for _, cmd := range rtCmd.Commands() {
			if cmd.Use == "transcribe" {
				found = cmd
				break
			}
		}
		if found == nil {
			t.Fatal("expected 'transcribe' subcommand to be registered on rtCmd")
		}
		if found.Short == "" {
			t.Error("expected 'transcribe' command to have a non-empty Short description")
		}
		if found.RunE == nil {
			t.Error("expected 'transcribe' command to have a RunE function set")
		}
	})

	t.Run("transcribe has all expected flags", func(t *testing.T) {
		expectedFlags := []struct {
			name     string
			flagType string
		}{
			{"audio-file", "string"},
			{"language", "string"},
			{"encoding", "string"},
			{"sample-rate", "int"},
			{"audio-type", "string"},
			{"chunk-size", "int"},
			{"partials", "bool"},
			{"operating-point", "string"},
			{"diarization", "string"},
			{"domain", "string"},
			{"output-locale", "string"},
			{"max-delay", "float64"},
			{"max-delay-mode", "string"},
			{"enable-entities", "bool"},
			{"additional-vocab", "stringSlice"},
			{"translate", "stringSlice"},
			{"audio-events", "bool"},
			{"audio-event-types", "stringSlice"},
			{"end-of-utterance-silence", "float64"},
		}

		for _, ef := range expectedFlags {
			f := rtTranscribeCmd.Flags().Lookup(ef.name)
			if f == nil {
				t.Errorf("expected flag %q to be registered on rtTranscribeCmd", ef.name)
				continue
			}
			if f.Value.Type() != ef.flagType {
				t.Errorf("flag %q: expected type %q, got %q", ef.name, ef.flagType, f.Value.Type())
			}
		}
	})

	t.Run("default flag values are correct", func(t *testing.T) {
		tests := []struct {
			name     string
			expected string
		}{
			{"audio-type", "raw"},
			{"chunk-size", "8192"},
			{"partials", "false"},
			{"audio-events", "false"},
			{"enable-entities", "false"},
			{"max-delay", "0"},
			{"end-of-utterance-silence", "0"},
			{"sample-rate", "0"},
		}

		for _, tt := range tests {
			f := rtTranscribeCmd.Flags().Lookup(tt.name)
			if f == nil {
				t.Errorf("flag %q not found", tt.name)
				continue
			}
			if f.DefValue != tt.expected {
				t.Errorf("flag %q: expected default %q, got %q", tt.name, tt.expected, f.DefValue)
			}
		}
	})
}
