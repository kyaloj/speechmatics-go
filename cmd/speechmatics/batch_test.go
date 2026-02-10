package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
	"github.com/spf13/cobra"
)

// ---------- parseAdditionalVocab tests ----------

func TestParseAdditionalVocab_PlainWords(t *testing.T) {
	raw := []string{"hello", "world"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Content != "hello" {
		t.Errorf("items[0].Content: expected %q, got %q", "hello", items[0].Content)
	}
	if items[1].Content != "world" {
		t.Errorf("items[1].Content: expected %q, got %q", "world", items[1].Content)
	}
	if len(items[0].SoundsLike) != 0 {
		t.Errorf("items[0].SoundsLike: expected empty, got %v", items[0].SoundsLike)
	}
	if len(items[1].SoundsLike) != 0 {
		t.Errorf("items[1].SoundsLike: expected empty, got %v", items[1].SoundsLike)
	}
}

func TestParseAdditionalVocab_WithHints(t *testing.T) {
	raw := []string{"gnocchi:nyoki,nochi"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Content != "gnocchi" {
		t.Errorf("Content: expected %q, got %q", "gnocchi", items[0].Content)
	}
	if len(items[0].SoundsLike) != 2 {
		t.Fatalf("SoundsLike: expected 2 hints, got %d", len(items[0].SoundsLike))
	}
	if items[0].SoundsLike[0] != "nyoki" {
		t.Errorf("SoundsLike[0]: expected %q, got %q", "nyoki", items[0].SoundsLike[0])
	}
	if items[0].SoundsLike[1] != "nochi" {
		t.Errorf("SoundsLike[1]: expected %q, got %q", "nochi", items[0].SoundsLike[1])
	}
}

func TestParseAdditionalVocab_SingleHint(t *testing.T) {
	raw := []string{"kubernetes:k8s"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Content != "kubernetes" {
		t.Errorf("Content: expected %q, got %q", "kubernetes", items[0].Content)
	}
	if len(items[0].SoundsLike) != 1 {
		t.Fatalf("SoundsLike: expected 1 hint, got %d", len(items[0].SoundsLike))
	}
	if items[0].SoundsLike[0] != "k8s" {
		t.Errorf("SoundsLike[0]: expected %q, got %q", "k8s", items[0].SoundsLike[0])
	}
}

func TestParseAdditionalVocab_EmptyEntries(t *testing.T) {
	raw := []string{"", "  ", "hello", ""}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item (empty entries skipped), got %d", len(items))
	}
	if items[0].Content != "hello" {
		t.Errorf("Content: expected %q, got %q", "hello", items[0].Content)
	}
}

func TestParseAdditionalVocab_EmptySlice(t *testing.T) {
	items, err := parseAdditionalVocab([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items, got %d", len(items))
	}
}

func TestParseAdditionalVocab_WhitespaceHandling(t *testing.T) {
	raw := []string{"  gnocchi : nyoki , nochi  "}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Content != "gnocchi" {
		t.Errorf("Content: expected %q, got %q", "gnocchi", items[0].Content)
	}
	if len(items[0].SoundsLike) != 2 {
		t.Fatalf("SoundsLike: expected 2 hints, got %d", len(items[0].SoundsLike))
	}
	if items[0].SoundsLike[0] != "nyoki" {
		t.Errorf("SoundsLike[0]: expected %q, got %q", "nyoki", items[0].SoundsLike[0])
	}
	if items[0].SoundsLike[1] != "nochi" {
		t.Errorf("SoundsLike[1]: expected %q, got %q", "nochi", items[0].SoundsLike[1])
	}
}

func TestParseAdditionalVocab_ColonInHint(t *testing.T) {
	// SplitN with limit 2 should only split on first colon.
	raw := []string{"word:hint1:extra"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Content != "word" {
		t.Errorf("Content: expected %q, got %q", "word", items[0].Content)
	}
	// The hint part is "hint1:extra" -- split on commas yields one entry.
	if len(items[0].SoundsLike) != 1 {
		t.Fatalf("SoundsLike: expected 1 hint, got %d", len(items[0].SoundsLike))
	}
	if items[0].SoundsLike[0] != "hint1:extra" {
		t.Errorf("SoundsLike[0]: expected %q, got %q", "hint1:extra", items[0].SoundsLike[0])
	}
}

func TestParseAdditionalVocab_EmptyHints(t *testing.T) {
	// "word:" should yield Content="word" with no SoundsLike entries.
	raw := []string{"word:"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Content != "word" {
		t.Errorf("Content: expected %q, got %q", "word", items[0].Content)
	}
	if len(items[0].SoundsLike) != 0 {
		t.Errorf("SoundsLike: expected empty (trailing empty hints filtered), got %v", items[0].SoundsLike)
	}
}

func TestParseAdditionalVocab_Mixed(t *testing.T) {
	raw := []string{"hello", "gnocchi:nyoki,nochi", "kubernetes:k8s"}
	items, err := parseAdditionalVocab(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}

	// First item: plain word.
	if items[0].Content != "hello" {
		t.Errorf("items[0].Content: expected %q, got %q", "hello", items[0].Content)
	}
	if len(items[0].SoundsLike) != 0 {
		t.Errorf("items[0].SoundsLike: expected empty, got %v", items[0].SoundsLike)
	}

	// Second item: word with two hints.
	if items[1].Content != "gnocchi" {
		t.Errorf("items[1].Content: expected %q, got %q", "gnocchi", items[1].Content)
	}
	if len(items[1].SoundsLike) != 2 {
		t.Fatalf("items[1].SoundsLike: expected 2 hints, got %d", len(items[1].SoundsLike))
	}

	// Third item: word with one hint.
	if items[2].Content != "kubernetes" {
		t.Errorf("items[2].Content: expected %q, got %q", "kubernetes", items[2].Content)
	}
	if len(items[2].SoundsLike) != 1 {
		t.Fatalf("items[2].SoundsLike: expected 1 hint, got %d", len(items[2].SoundsLike))
	}
}

func TestParseAdditionalVocab_TableDriven(t *testing.T) {
	tests := []struct {
		name          string
		input         []string
		wantLen       int
		wantContent   []string
		wantHintCounts []int
	}{
		{
			name:          "empty input",
			input:         []string{},
			wantLen:       0,
			wantContent:   nil,
			wantHintCounts: nil,
		},
		{
			name:           "single plain word",
			input:          []string{"hello"},
			wantLen:        1,
			wantContent:    []string{"hello"},
			wantHintCounts: []int{0},
		},
		{
			name:           "single word with one hint",
			input:          []string{"kubernetes:k8s"},
			wantLen:        1,
			wantContent:    []string{"kubernetes"},
			wantHintCounts: []int{1},
		},
		{
			name:           "single word with multiple hints",
			input:          []string{"gnocchi:nyoki,nochi,noki"},
			wantLen:        1,
			wantContent:    []string{"gnocchi"},
			wantHintCounts: []int{3},
		},
		{
			name:           "mixed plain and hinted",
			input:          []string{"hello", "gnocchi:nyoki,nochi"},
			wantLen:        2,
			wantContent:    []string{"hello", "gnocchi"},
			wantHintCounts: []int{0, 2},
		},
		{
			name:           "only whitespace entries",
			input:          []string{"", " ", "  "},
			wantLen:        0,
			wantContent:    nil,
			wantHintCounts: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, err := parseAdditionalVocab(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(items) != tt.wantLen {
				t.Fatalf("expected %d items, got %d", tt.wantLen, len(items))
			}
			for i := range items {
				if items[i].Content != tt.wantContent[i] {
					t.Errorf("items[%d].Content: expected %q, got %q", i, tt.wantContent[i], items[i].Content)
				}
				if len(items[i].SoundsLike) != tt.wantHintCounts[i] {
					t.Errorf("items[%d].SoundsLike: expected %d hints, got %d", i, tt.wantHintCounts[i], len(items[i].SoundsLike))
				}
			}
		})
	}
}

// ---------- buildBatchJobConfig tests ----------

// newTestSubmitCmd creates a fresh cobra.Command with the same flags as
// batchSubmitCmd. This isolates test state from the global command tree.
func newTestSubmitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:  "submit",
		RunE: func(cmd *cobra.Command, args []string) error { return nil },
	}

	sf := cmd.Flags()
	sf.String("audio-file", "", "Path to the audio file to transcribe")
	sf.String("audio-url", "", "URL of the audio file to transcribe")
	sf.String("language", "", "Language code for transcription (required)")
	sf.Bool("wait", false, "Wait for the job to complete and retrieve the transcript")
	sf.String("format", "json", "Output format for transcript: json, text, or srt")
	sf.Duration("poll-interval", 5*time.Second, "Polling interval when waiting for job completion")
	sf.Duration("timeout", 30*time.Minute, "Maximum time to wait for job completion")
	sf.String("operating-point", "", "Transcription operating point: standard or enhanced")
	sf.String("diarization", "", "Diarization mode (e.g. speaker)")
	sf.String("domain", "", "Specialized language model domain")
	sf.String("output-locale", "", "Output transcript locale")
	sf.StringSlice("additional-vocab", nil, "Additional vocabulary items (word or word:hint1,hint2)")
	sf.Bool("enable-entities", false, "Enable entity recognition")
	sf.Bool("sentiment", false, "Enable sentiment analysis")
	sf.Bool("summarize", false, "Enable transcript summarization")
	sf.Bool("chapters", false, "Enable automatic chapter detection")
	sf.Bool("topics", false, "Enable topic detection")
	sf.String("summary-type", "", "Summary type (e.g. bullets, paragraphs)")
	sf.String("summary-length", "", "Summary length (e.g. brief, detailed)")
	sf.String("summary-content-type", "", "Summary content type (e.g. informative, conversational)")
	sf.StringSlice("topic-list", nil, "List of expected topics for topic detection")
	sf.StringSlice("translate", nil, "Target language codes for translation")
	sf.Bool("audio-events", false, "Enable audio event detection")
	sf.StringSlice("audio-event-types", nil, "Audio event types to detect")
	sf.String("notification-url", "", "Webhook URL for job completion notification")
	sf.String("tracking-title", "", "User-defined title for job tracking")
	sf.String("tracking-reference", "", "User-defined reference for job tracking")
	sf.StringSlice("tracking-tags", nil, "User-defined tags for job tracking")
	sf.StringSlice("fetch-auth-header", nil, "Auth headers for fetching audio from URL")

	return cmd
}

func TestBuildBatchJobConfig_BasicLanguage(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.Type != "transcription" {
		t.Errorf("Type: expected %q, got %q", "transcription", config.Type)
	}
	if config.TranscriptionConfig.Language != "en" {
		t.Errorf("Language: expected %q, got %q", "en", config.TranscriptionConfig.Language)
	}

	// All optional configs should be nil.
	if config.SentimentAnalysisConfig != nil {
		t.Error("SentimentAnalysisConfig: expected nil")
	}
	if config.SummarizationConfig != nil {
		t.Error("SummarizationConfig: expected nil")
	}
	if config.AutoChaptersConfig != nil {
		t.Error("AutoChaptersConfig: expected nil")
	}
	if config.TopicDetectionConfig != nil {
		t.Error("TopicDetectionConfig: expected nil")
	}
	if config.TranslationConfig != nil {
		t.Error("TranslationConfig: expected nil")
	}
	if config.AudioEventsConfig != nil {
		t.Error("AudioEventsConfig: expected nil")
	}
	if config.Tracking != nil {
		t.Error("Tracking: expected nil")
	}
	if len(config.NotificationConfig) != 0 {
		t.Errorf("NotificationConfig: expected empty, got %d entries", len(config.NotificationConfig))
	}
}

func TestBuildBatchJobConfig_TranscriptionSettings(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "fr")
	_ = cmd.Flags().Set("operating-point", "enhanced")
	_ = cmd.Flags().Set("diarization", "speaker")
	_ = cmd.Flags().Set("domain", "finance")
	_ = cmd.Flags().Set("output-locale", "fr-FR")
	_ = cmd.Flags().Set("enable-entities", "true")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tc := config.TranscriptionConfig
	if tc.Language != "fr" {
		t.Errorf("Language: expected %q, got %q", "fr", tc.Language)
	}
	if tc.OperatingPoint != "enhanced" {
		t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", tc.OperatingPoint)
	}
	if tc.Diarization != "speaker" {
		t.Errorf("Diarization: expected %q, got %q", "speaker", tc.Diarization)
	}
	if tc.Domain != "finance" {
		t.Errorf("Domain: expected %q, got %q", "finance", tc.Domain)
	}
	if tc.OutputLocale != "fr-FR" {
		t.Errorf("OutputLocale: expected %q, got %q", "fr-FR", tc.OutputLocale)
	}
	if !tc.EnableEntities {
		t.Error("EnableEntities: expected true")
	}
}

func TestBuildBatchJobConfig_AdditionalVocab(t *testing.T) {
	// Note: cobra's StringSlice flag splits on commas, so "gnocchi:nyoki,nochi"
	// becomes two entries: "gnocchi:nyoki" and "nochi". To test multi-hint vocab,
	// we use separate Set calls for each entry.
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("additional-vocab", "gnocchi:nyoki")
	_ = cmd.Flags().Set("additional-vocab", "hello")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	vocab := config.TranscriptionConfig.AdditionalVocab
	if len(vocab) != 2 {
		t.Fatalf("AdditionalVocab: expected 2 items, got %d", len(vocab))
	}
	if vocab[0].Content != "gnocchi" {
		t.Errorf("vocab[0].Content: expected %q, got %q", "gnocchi", vocab[0].Content)
	}
	if len(vocab[0].SoundsLike) != 1 {
		t.Errorf("vocab[0].SoundsLike: expected 1, got %d", len(vocab[0].SoundsLike))
	}
	if vocab[0].SoundsLike[0] != "nyoki" {
		t.Errorf("vocab[0].SoundsLike[0]: expected %q, got %q", "nyoki", vocab[0].SoundsLike[0])
	}
	if vocab[1].Content != "hello" {
		t.Errorf("vocab[1].Content: expected %q, got %q", "hello", vocab[1].Content)
	}
}

func TestBuildBatchJobConfig_SentimentAnalysis(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("sentiment", "true")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.SentimentAnalysisConfig == nil {
		t.Fatal("SentimentAnalysisConfig: expected non-nil when --sentiment is set")
	}
}

func TestBuildBatchJobConfig_SentimentDisabled(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	// Do not set --sentiment; default is false.

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.SentimentAnalysisConfig != nil {
		t.Error("SentimentAnalysisConfig: expected nil when --sentiment is not set")
	}
}

func TestBuildBatchJobConfig_Summarization(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("summarize", "true")
	_ = cmd.Flags().Set("summary-type", "bullets")
	_ = cmd.Flags().Set("summary-length", "brief")
	_ = cmd.Flags().Set("summary-content-type", "informative")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.SummarizationConfig == nil {
		t.Fatal("SummarizationConfig: expected non-nil when --summarize is set")
	}
	if config.SummarizationConfig.SummaryType != "bullets" {
		t.Errorf("SummaryType: expected %q, got %q", "bullets", config.SummarizationConfig.SummaryType)
	}
	if config.SummarizationConfig.SummaryLength != "brief" {
		t.Errorf("SummaryLength: expected %q, got %q", "brief", config.SummarizationConfig.SummaryLength)
	}
	if config.SummarizationConfig.ContentType != "informative" {
		t.Errorf("ContentType: expected %q, got %q", "informative", config.SummarizationConfig.ContentType)
	}
}

func TestBuildBatchJobConfig_SummarizationDisabled(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.SummarizationConfig != nil {
		t.Error("SummarizationConfig: expected nil when --summarize is not set")
	}
}

func TestBuildBatchJobConfig_AutoChapters(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("chapters", "true")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.AutoChaptersConfig == nil {
		t.Fatal("AutoChaptersConfig: expected non-nil when --chapters is set")
	}
}

func TestBuildBatchJobConfig_TopicDetection(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("topics", "true")
	_ = cmd.Flags().Set("topic-list", "politics")
	_ = cmd.Flags().Set("topic-list", "sports")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.TopicDetectionConfig == nil {
		t.Fatal("TopicDetectionConfig: expected non-nil when --topics is set")
	}
	if len(config.TopicDetectionConfig.Topics) != 2 {
		t.Fatalf("Topics: expected 2 items, got %d", len(config.TopicDetectionConfig.Topics))
	}
	if config.TopicDetectionConfig.Topics[0] != "politics" {
		t.Errorf("Topics[0]: expected %q, got %q", "politics", config.TopicDetectionConfig.Topics[0])
	}
	if config.TopicDetectionConfig.Topics[1] != "sports" {
		t.Errorf("Topics[1]: expected %q, got %q", "sports", config.TopicDetectionConfig.Topics[1])
	}
}

func TestBuildBatchJobConfig_TopicDetectionWithoutList(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("topics", "true")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.TopicDetectionConfig == nil {
		t.Fatal("TopicDetectionConfig: expected non-nil when --topics is set")
	}
	if len(config.TopicDetectionConfig.Topics) != 0 {
		t.Errorf("Topics: expected 0 items (no topic-list), got %d", len(config.TopicDetectionConfig.Topics))
	}
}

func TestBuildBatchJobConfig_Translation(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("translate", "es")
	_ = cmd.Flags().Set("translate", "fr")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.TranslationConfig == nil {
		t.Fatal("TranslationConfig: expected non-nil when --translate is set")
	}
	if len(config.TranslationConfig.TargetLanguages) != 2 {
		t.Fatalf("TargetLanguages: expected 2 items, got %d", len(config.TranslationConfig.TargetLanguages))
	}
	if config.TranslationConfig.TargetLanguages[0] != "es" {
		t.Errorf("TargetLanguages[0]: expected %q, got %q", "es", config.TranslationConfig.TargetLanguages[0])
	}
	if config.TranslationConfig.TargetLanguages[1] != "fr" {
		t.Errorf("TargetLanguages[1]: expected %q, got %q", "fr", config.TranslationConfig.TargetLanguages[1])
	}
}

func TestBuildBatchJobConfig_TranslationNotSet(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.TranslationConfig != nil {
		t.Error("TranslationConfig: expected nil when --translate is not set")
	}
}

func TestBuildBatchJobConfig_AudioEvents(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-events", "true")
	_ = cmd.Flags().Set("audio-event-types", "laughter")
	_ = cmd.Flags().Set("audio-event-types", "applause")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.AudioEventsConfig == nil {
		t.Fatal("AudioEventsConfig: expected non-nil when --audio-events is set")
	}
	if len(config.AudioEventsConfig.Types) != 2 {
		t.Fatalf("AudioEventsConfig.Types: expected 2, got %d", len(config.AudioEventsConfig.Types))
	}
	if config.AudioEventsConfig.Types[0] != "laughter" {
		t.Errorf("Types[0]: expected %q, got %q", "laughter", config.AudioEventsConfig.Types[0])
	}
	if config.AudioEventsConfig.Types[1] != "applause" {
		t.Errorf("Types[1]: expected %q, got %q", "applause", config.AudioEventsConfig.Types[1])
	}
}

func TestBuildBatchJobConfig_AudioEventsWithoutTypes(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-events", "true")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.AudioEventsConfig == nil {
		t.Fatal("AudioEventsConfig: expected non-nil when --audio-events is set")
	}
	if len(config.AudioEventsConfig.Types) != 0 {
		t.Errorf("AudioEventsConfig.Types: expected 0 items, got %d", len(config.AudioEventsConfig.Types))
	}
}

func TestBuildBatchJobConfig_AudioEventsDisabled(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.AudioEventsConfig != nil {
		t.Error("AudioEventsConfig: expected nil when --audio-events is not set")
	}
}

func TestBuildBatchJobConfig_NotificationURL(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("notification-url", "https://hooks.example.com/callback")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(config.NotificationConfig) != 1 {
		t.Fatalf("NotificationConfig: expected 1 entry, got %d", len(config.NotificationConfig))
	}
	if config.NotificationConfig[0].URL != "https://hooks.example.com/callback" {
		t.Errorf("NotificationConfig[0].URL: expected %q, got %q",
			"https://hooks.example.com/callback", config.NotificationConfig[0].URL)
	}
}

func TestBuildBatchJobConfig_NotificationNotSet(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(config.NotificationConfig) != 0 {
		t.Errorf("NotificationConfig: expected 0 entries when --notification-url not set, got %d", len(config.NotificationConfig))
	}
}

func TestBuildBatchJobConfig_Tracking(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("tracking-title", "My Job")
	_ = cmd.Flags().Set("tracking-reference", "ref-123")
	_ = cmd.Flags().Set("tracking-tags", "tag1")
	_ = cmd.Flags().Set("tracking-tags", "tag2")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.Tracking == nil {
		t.Fatal("Tracking: expected non-nil when tracking flags are set")
	}
	if config.Tracking.Title != "My Job" {
		t.Errorf("Tracking.Title: expected %q, got %q", "My Job", config.Tracking.Title)
	}
	if config.Tracking.Reference != "ref-123" {
		t.Errorf("Tracking.Reference: expected %q, got %q", "ref-123", config.Tracking.Reference)
	}
	if len(config.Tracking.Tags) != 2 {
		t.Fatalf("Tracking.Tags: expected 2, got %d", len(config.Tracking.Tags))
	}
	if config.Tracking.Tags[0] != "tag1" {
		t.Errorf("Tags[0]: expected %q, got %q", "tag1", config.Tracking.Tags[0])
	}
	if config.Tracking.Tags[1] != "tag2" {
		t.Errorf("Tags[1]: expected %q, got %q", "tag2", config.Tracking.Tags[1])
	}
}

func TestBuildBatchJobConfig_TrackingTitleOnly(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("tracking-title", "Just Title")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.Tracking == nil {
		t.Fatal("Tracking: expected non-nil when --tracking-title is set")
	}
	if config.Tracking.Title != "Just Title" {
		t.Errorf("Tracking.Title: expected %q, got %q", "Just Title", config.Tracking.Title)
	}
	if config.Tracking.Reference != "" {
		t.Errorf("Tracking.Reference: expected empty, got %q", config.Tracking.Reference)
	}
}

func TestBuildBatchJobConfig_TrackingNotSet(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.Tracking != nil {
		t.Error("Tracking: expected nil when no tracking flags are set")
	}
}

func TestBuildBatchJobConfig_AllFeatures(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("operating-point", "enhanced")
	_ = cmd.Flags().Set("diarization", "speaker")
	_ = cmd.Flags().Set("enable-entities", "true")
	_ = cmd.Flags().Set("sentiment", "true")
	_ = cmd.Flags().Set("summarize", "true")
	_ = cmd.Flags().Set("summary-type", "paragraphs")
	_ = cmd.Flags().Set("chapters", "true")
	_ = cmd.Flags().Set("topics", "true")
	_ = cmd.Flags().Set("translate", "de")
	_ = cmd.Flags().Set("audio-events", "true")
	_ = cmd.Flags().Set("notification-url", "https://example.com/hook")
	_ = cmd.Flags().Set("tracking-title", "All Features")
	_ = cmd.Flags().Set("additional-vocab", "speechmatics:speechmatix")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify all optional features are enabled.
	if config.SentimentAnalysisConfig == nil {
		t.Error("SentimentAnalysisConfig: expected non-nil")
	}
	if config.SummarizationConfig == nil {
		t.Error("SummarizationConfig: expected non-nil")
	}
	if config.AutoChaptersConfig == nil {
		t.Error("AutoChaptersConfig: expected non-nil")
	}
	if config.TopicDetectionConfig == nil {
		t.Error("TopicDetectionConfig: expected non-nil")
	}
	if config.TranslationConfig == nil {
		t.Error("TranslationConfig: expected non-nil")
	}
	if config.AudioEventsConfig == nil {
		t.Error("AudioEventsConfig: expected non-nil")
	}
	if len(config.NotificationConfig) != 1 {
		t.Errorf("NotificationConfig: expected 1 entry, got %d", len(config.NotificationConfig))
	}
	if config.Tracking == nil {
		t.Error("Tracking: expected non-nil")
	}
	if len(config.TranscriptionConfig.AdditionalVocab) != 1 {
		t.Errorf("AdditionalVocab: expected 1 item, got %d", len(config.TranscriptionConfig.AdditionalVocab))
	}
	if !config.TranscriptionConfig.EnableEntities {
		t.Error("EnableEntities: expected true")
	}
	if config.TranscriptionConfig.Diarization != "speaker" {
		t.Errorf("Diarization: expected %q, got %q", "speaker", config.TranscriptionConfig.Diarization)
	}
}

// ---------- Batch submit validation tests ----------

func TestBatchSubmitValidation_NoAudioSource(t *testing.T) {
	// Ensure env vars don't interfere.
	t.Setenv("SPEECHMATICS_API_KEY", "test-key")

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	// Do not set --audio-file or --audio-url.

	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected error when neither --audio-file nor --audio-url is set")
	}
	if !strings.Contains(err.Error(), "either --audio-file or --audio-url must be specified") {
		t.Errorf("unexpected error message: %q", err.Error())
	}
}

func TestBatchSubmitValidation_BothAudioSources(t *testing.T) {
	t.Setenv("SPEECHMATICS_API_KEY", "test-key")

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", "/tmp/test.wav")
	_ = cmd.Flags().Set("audio-url", "https://example.com/test.wav")

	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected error when both --audio-file and --audio-url are set")
	}
	if !strings.Contains(err.Error(), "only one of --audio-file or --audio-url may be specified") {
		t.Errorf("unexpected error message: %q", err.Error())
	}
}

// ---------- Batch command structure tests ----------

func TestBatchCommandStructure_ParentExists(t *testing.T) {
	if batchCmd == nil {
		t.Fatal("batchCmd is nil")
	}
	if batchCmd.Use != "batch" {
		t.Errorf("batchCmd.Use: expected %q, got %q", "batch", batchCmd.Use)
	}
}

func TestBatchCommandStructure_SubcommandNames(t *testing.T) {
	expectedSubcmds := map[string]bool{
		"submit":     false,
		"status":     false,
		"transcript": false,
		"list":       false,
		"delete":     false,
	}

	for _, sub := range batchCmd.Commands() {
		if _, ok := expectedSubcmds[sub.Use]; ok {
			expectedSubcmds[sub.Use] = true
		}
	}

	for name, found := range expectedSubcmds {
		if !found {
			t.Errorf("expected subcommand %q not found under batchCmd", name)
		}
	}
}

func TestBatchCommandStructure_SubmitHasRunE(t *testing.T) {
	if batchSubmitCmd.RunE == nil {
		t.Error("batchSubmitCmd.RunE is nil; expected a RunE function")
	}
}

func TestBatchCommandStructure_StatusHasRunE(t *testing.T) {
	if batchStatusCmd.RunE == nil {
		t.Error("batchStatusCmd.RunE is nil; expected a RunE function")
	}
}

func TestBatchCommandStructure_TranscriptHasRunE(t *testing.T) {
	if batchTranscriptCmd.RunE == nil {
		t.Error("batchTranscriptCmd.RunE is nil; expected a RunE function")
	}
}

func TestBatchCommandStructure_ListHasRunE(t *testing.T) {
	if batchListCmd.RunE == nil {
		t.Error("batchListCmd.RunE is nil; expected a RunE function")
	}
}

func TestBatchCommandStructure_DeleteHasRunE(t *testing.T) {
	if batchDeleteCmd.RunE == nil {
		t.Error("batchDeleteCmd.RunE is nil; expected a RunE function")
	}
}

func TestBatchCommandStructure_BatchIsChildOfRoot(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "batch" {
			found = true
			break
		}
	}
	if !found {
		t.Error("batchCmd is not a child of rootCmd")
	}
}

// ---------- Flag definition tests ----------

func TestBatchSubmitFlags_Exist(t *testing.T) {
	expectedFlags := []string{
		"audio-file", "audio-url", "language", "wait", "format",
		"poll-interval", "timeout", "operating-point", "diarization",
		"domain", "output-locale", "additional-vocab", "enable-entities",
		"sentiment", "summarize", "chapters", "topics",
		"summary-type", "summary-length", "summary-content-type",
		"topic-list", "translate", "audio-events", "audio-event-types",
		"notification-url", "tracking-title", "tracking-reference",
		"tracking-tags", "fetch-auth-header",
	}

	for _, name := range expectedFlags {
		f := batchSubmitCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("expected flag %q on batchSubmitCmd, not found", name)
		}
	}
}

func TestBatchStatusFlags_Exist(t *testing.T) {
	f := batchStatusCmd.Flags().Lookup("job-id")
	if f == nil {
		t.Error("expected flag \"job-id\" on batchStatusCmd, not found")
	}
}

func TestBatchTranscriptFlags_Exist(t *testing.T) {
	expectedFlags := []string{"job-id", "format"}
	for _, name := range expectedFlags {
		f := batchTranscriptCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("expected flag %q on batchTranscriptCmd, not found", name)
		}
	}
}

func TestBatchListFlags_Exist(t *testing.T) {
	expectedFlags := []string{"limit", "created-before"}
	for _, name := range expectedFlags {
		f := batchListCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("expected flag %q on batchListCmd, not found", name)
		}
	}
}

func TestBatchDeleteFlags_Exist(t *testing.T) {
	expectedFlags := []string{"job-id", "force"}
	for _, name := range expectedFlags {
		f := batchDeleteCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("expected flag %q on batchDeleteCmd, not found", name)
		}
	}
}

func TestBatchSubmitFlags_DefaultValues(t *testing.T) {
	tests := []struct {
		flag     string
		expected string
	}{
		{"format", "json"},
		{"audio-file", ""},
		{"audio-url", ""},
		{"language", ""},
		{"operating-point", ""},
		{"diarization", ""},
		{"domain", ""},
		{"output-locale", ""},
		{"notification-url", ""},
		{"tracking-title", ""},
		{"tracking-reference", ""},
		{"summary-type", ""},
		{"summary-length", ""},
		{"summary-content-type", ""},
	}

	for _, tt := range tests {
		f := batchSubmitCmd.Flags().Lookup(tt.flag)
		if f == nil {
			t.Errorf("flag %q not found", tt.flag)
			continue
		}
		if f.DefValue != tt.expected {
			t.Errorf("flag %q default: expected %q, got %q", tt.flag, tt.expected, f.DefValue)
		}
	}
}

func TestBatchSubmitFlags_BoolDefaults(t *testing.T) {
	boolFlags := []string{
		"wait", "enable-entities", "sentiment", "summarize",
		"chapters", "topics", "audio-events",
	}

	for _, name := range boolFlags {
		f := batchSubmitCmd.Flags().Lookup(name)
		if f == nil {
			t.Errorf("flag %q not found", name)
			continue
		}
		if f.DefValue != "false" {
			t.Errorf("flag %q default: expected %q, got %q", name, "false", f.DefValue)
		}
	}
}

func TestBatchTranscriptFlags_DefaultFormat(t *testing.T) {
	f := batchTranscriptCmd.Flags().Lookup("format")
	if f == nil {
		t.Fatal("flag \"format\" not found on batchTranscriptCmd")
	}
	if f.DefValue != "json" {
		t.Errorf("format default: expected %q, got %q", "json", f.DefValue)
	}
}

func TestBatchDeleteFlags_ForceDefault(t *testing.T) {
	f := batchDeleteCmd.Flags().Lookup("force")
	if f == nil {
		t.Fatal("flag \"force\" not found on batchDeleteCmd")
	}
	if f.DefValue != "false" {
		t.Errorf("force default: expected %q, got %q", "false", f.DefValue)
	}
}

// ---------- buildBatchJobConfig table-driven tests ----------

func TestBuildBatchJobConfig_TableDriven(t *testing.T) {
	tests := []struct {
		name   string
		flags  map[string]string
		verify func(t *testing.T, config models.BatchJobConfig)
	}{
		{
			name:  "minimal language only",
			flags: map[string]string{"language": "en"},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.Type != "transcription" {
					t.Errorf("Type: expected %q, got %q", "transcription", config.Type)
				}
				if config.TranscriptionConfig.Language != "en" {
					t.Errorf("Language: expected %q, got %q", "en", config.TranscriptionConfig.Language)
				}
			},
		},
		{
			name: "operating point enhanced",
			flags: map[string]string{
				"language":        "en",
				"operating-point": "enhanced",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.TranscriptionConfig.OperatingPoint != "enhanced" {
					t.Errorf("OperatingPoint: expected %q, got %q", "enhanced", config.TranscriptionConfig.OperatingPoint)
				}
			},
		},
		{
			name: "operating point standard",
			flags: map[string]string{
				"language":        "de",
				"operating-point": "standard",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.TranscriptionConfig.OperatingPoint != "standard" {
					t.Errorf("OperatingPoint: expected %q, got %q", "standard", config.TranscriptionConfig.OperatingPoint)
				}
				if config.TranscriptionConfig.Language != "de" {
					t.Errorf("Language: expected %q, got %q", "de", config.TranscriptionConfig.Language)
				}
			},
		},
		{
			name: "diarization speaker",
			flags: map[string]string{
				"language":    "en",
				"diarization": "speaker",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.TranscriptionConfig.Diarization != "speaker" {
					t.Errorf("Diarization: expected %q, got %q", "speaker", config.TranscriptionConfig.Diarization)
				}
			},
		},
		{
			name: "sentiment enabled",
			flags: map[string]string{
				"language":  "en",
				"sentiment": "true",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.SentimentAnalysisConfig == nil {
					t.Error("SentimentAnalysisConfig: expected non-nil")
				}
			},
		},
		{
			name: "chapters enabled",
			flags: map[string]string{
				"language": "en",
				"chapters": "true",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if config.AutoChaptersConfig == nil {
					t.Error("AutoChaptersConfig: expected non-nil")
				}
			},
		},
		{
			name: "notification url set",
			flags: map[string]string{
				"language":         "en",
				"notification-url": "https://hooks.example.com/done",
			},
			verify: func(t *testing.T, config models.BatchJobConfig) {
				t.Helper()
				if len(config.NotificationConfig) != 1 {
					t.Fatalf("NotificationConfig: expected 1, got %d", len(config.NotificationConfig))
				}
				if config.NotificationConfig[0].URL != "https://hooks.example.com/done" {
					t.Errorf("URL: expected %q, got %q", "https://hooks.example.com/done", config.NotificationConfig[0].URL)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newTestSubmitCmd()
			for k, v := range tt.flags {
				if err := cmd.Flags().Set(k, v); err != nil {
					t.Fatalf("failed to set flag %q=%q: %v", k, v, err)
				}
			}

			config, err := buildBatchJobConfig(cmd)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			tt.verify(t, config)
		})
	}
}

// ---------- Mock server + end-to-end tests ----------

// newBatchMockServer creates an httptest.Server that responds to the batch API
// endpoints. It returns the server and a cleanup function.
func newBatchMockServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	// POST /v2/jobs - Submit job.
	mux.HandleFunc("/v2/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "test-job-123"})
			return
		}

		// GET /v2/jobs - List jobs.
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"jobs": []map[string]interface{}{
					{
						"id":         "test-job-123",
						"status":     "done",
						"created_at": "2024-01-01T00:00:00Z",
						"data_name":  "test.wav",
						"duration":   10.5,
					},
					{
						"id":         "test-job-456",
						"status":     "running",
						"created_at": "2024-01-02T00:00:00Z",
						"data_name":  "test2.wav",
						"duration":   20.0,
					},
				},
			})
			return
		}

		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// GET /v2/jobs/{id} - Job status.
	mux.HandleFunc("/v2/jobs/test-job-123", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":         "test-job-123",
				"status":     "done",
				"created_at": "2024-01-01T00:00:00Z",
				"data_name":  "test.wav",
				"duration":   10.5,
			},
		})
	})

	// GET /v2/jobs/{id}/transcript - Transcript.
	mux.HandleFunc("/v2/jobs/test-job-123/transcript", func(w http.ResponseWriter, r *http.Request) {
		format := r.URL.Query().Get("format")
		switch format {
		case "txt":
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, "Hello, this is a test transcript.")
		case "srt":
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, "1\n00:00:00,000 --> 00:00:05,000\nHello, this is a test transcript.\n")
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"format": "2.9",
				"job": map[string]interface{}{
					"id":         "test-job-123",
					"status":     "done",
					"created_at": "2024-01-01T00:00:00Z",
					"data_name":  "test.wav",
					"duration":   10.5,
				},
				"results": []map[string]interface{}{
					{
						"type":       "word",
						"start_time": 0.0,
						"end_time":   0.5,
						"alternatives": []map[string]interface{}{
							{"content": "Hello", "confidence": 0.99},
						},
					},
				},
			})
		}
	})

	return httptest.NewServer(mux)
}

func TestBatchE2E_SubmitJobWithFile(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	// Create a temp audio file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "test-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data"))
	tmpFile.Close()

	f, err := os.Open(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to open temp file: %v", err)
	}
	defer f.Close()

	jobID, err := bc.SubmitJob(context.Background(), models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}, f, "test.wav")

	if err != nil {
		t.Fatalf("SubmitJob returned error: %v", err)
	}
	if jobID != "test-job-123" {
		t.Errorf("expected job ID %q, got %q", "test-job-123", jobID)
	}
}

func TestBatchE2E_SubmitJobFromURL(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
		FetchData: &models.FetchData{
			URL: "https://example.com/audio.wav",
		},
	}

	jobID, err := bc.SubmitJobFromURL(context.Background(), config)
	if err != nil {
		t.Fatalf("SubmitJobFromURL returned error: %v", err)
	}
	if jobID != "test-job-123" {
		t.Errorf("expected job ID %q, got %q", "test-job-123", jobID)
	}
}

func TestBatchE2E_GetJobStatus(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	status, err := bc.GetJobStatus(context.Background(), "test-job-123")
	if err != nil {
		t.Fatalf("GetJobStatus returned error: %v", err)
	}

	if status.ID != "test-job-123" {
		t.Errorf("ID: expected %q, got %q", "test-job-123", status.ID)
	}
	if status.Status != "done" {
		t.Errorf("Status: expected %q, got %q", "done", status.Status)
	}
	if status.DataName != "test.wav" {
		t.Errorf("DataName: expected %q, got %q", "test.wav", status.DataName)
	}
	if status.Duration != 10.5 {
		t.Errorf("Duration: expected %f, got %f", 10.5, status.Duration)
	}
	if status.CreatedAt != "2024-01-01T00:00:00Z" {
		t.Errorf("CreatedAt: expected %q, got %q", "2024-01-01T00:00:00Z", status.CreatedAt)
	}
}

func TestBatchE2E_GetTranscriptionResult(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	result, err := bc.GetTranscriptionResult(context.Background(), "test-job-123")
	if err != nil {
		t.Fatalf("GetTranscriptionResult returned error: %v", err)
	}

	if result.Format != "2.9" {
		t.Errorf("Format: expected %q, got %q", "2.9", result.Format)
	}
	if len(result.Results) != 1 {
		t.Fatalf("Results: expected 1 item, got %d", len(result.Results))
	}
	if result.Results[0].Type != "word" {
		t.Errorf("Results[0].Type: expected %q, got %q", "word", result.Results[0].Type)
	}
	if len(result.Results[0].Alternatives) != 1 {
		t.Fatalf("Alternatives: expected 1, got %d", len(result.Results[0].Alternatives))
	}
	if result.Results[0].Alternatives[0].Content != "Hello" {
		t.Errorf("Content: expected %q, got %q", "Hello", result.Results[0].Alternatives[0].Content)
	}
}

func TestBatchE2E_GetTranscriptionText(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	text, err := bc.GetTranscriptionText(context.Background(), "test-job-123")
	if err != nil {
		t.Fatalf("GetTranscriptionText returned error: %v", err)
	}

	expected := "Hello, this is a test transcript."
	if text != expected {
		t.Errorf("expected %q, got %q", expected, text)
	}
}

func TestBatchE2E_GetTranscriptionSRT(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	srt, err := bc.GetTranscriptionSRT(context.Background(), "test-job-123")
	if err != nil {
		t.Fatalf("GetTranscriptionSRT returned error: %v", err)
	}

	if !strings.Contains(srt, "00:00:00,000") {
		t.Errorf("expected SRT timestamps in output, got: %q", srt)
	}
	if !strings.Contains(srt, "Hello, this is a test transcript.") {
		t.Errorf("expected transcript text in SRT output, got: %q", srt)
	}
}

func TestBatchE2E_ListJobs(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	jobs, err := bc.ListJobs(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}

	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].ID != "test-job-123" {
		t.Errorf("jobs[0].ID: expected %q, got %q", "test-job-123", jobs[0].ID)
	}
	if jobs[0].Status != "done" {
		t.Errorf("jobs[0].Status: expected %q, got %q", "done", jobs[0].Status)
	}
	if jobs[1].ID != "test-job-456" {
		t.Errorf("jobs[1].ID: expected %q, got %q", "test-job-456", jobs[1].ID)
	}
	if jobs[1].Status != "running" {
		t.Errorf("jobs[1].Status: expected %q, got %q", "running", jobs[1].Status)
	}
}

func TestBatchE2E_DeleteJob(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	err := bc.DeleteJob(context.Background(), "test-job-123", false)
	if err != nil {
		t.Fatalf("DeleteJob returned error: %v", err)
	}
}

func TestBatchE2E_DeleteJobForce(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	err := bc.DeleteJob(context.Background(), "test-job-123", true)
	if err != nil {
		t.Fatalf("DeleteJob (force) returned error: %v", err)
	}
}

// ---------- Mock server verifying request contents ----------

func TestBatchE2E_SubmitJobVerifyConfig(t *testing.T) {
	var receivedConfig models.BatchJobConfig

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/jobs" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// Parse multipart form.
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		configStr := r.FormValue("config")
		if configStr == "" {
			http.Error(w, "missing config", http.StatusBadRequest)
			return
		}

		if err := json.Unmarshal([]byte(configStr), &receivedConfig); err != nil {
			http.Error(w, "invalid config JSON", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "verified-job-123"})
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language:       "en",
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
			EnableEntities: true,
			AdditionalVocab: []models.AdditionalVocabItem{
				{Content: "gnocchi", SoundsLike: []string{"nyoki"}},
			},
		},
		SentimentAnalysisConfig: &models.SentimentAnalysisConfig{},
		SummarizationConfig: &models.SummarizationConfig{
			SummaryType:   "bullets",
			SummaryLength: "brief",
		},
		AutoChaptersConfig: &models.AutoChaptersConfig{},
		TopicDetectionConfig: &models.TopicDetectionConfig{
			Topics: []string{"politics", "sports"},
		},
		TranslationConfig: &models.TranslationConfig{
			TargetLanguages: []string{"es", "fr"},
		},
		AudioEventsConfig: &models.AudioEventsConfig{
			Types: []string{"laughter"},
		},
		NotificationConfig: []models.NotificationEntry{
			{URL: "https://example.com/hook"},
		},
		Tracking: &models.Tracking{
			Title:     "Test Job",
			Reference: "ref-abc",
			Tags:      []string{"test"},
		},
	}

	f := strings.NewReader("fake audio data")
	jobID, err := bc.SubmitJob(context.Background(), config, f, "test.wav")
	if err != nil {
		t.Fatalf("SubmitJob returned error: %v", err)
	}
	if jobID != "verified-job-123" {
		t.Errorf("jobID: expected %q, got %q", "verified-job-123", jobID)
	}

	// Verify the received config matches what was sent.
	if receivedConfig.Type != "transcription" {
		t.Errorf("received Type: expected %q, got %q", "transcription", receivedConfig.Type)
	}
	if receivedConfig.TranscriptionConfig.Language != "en" {
		t.Errorf("received Language: expected %q, got %q", "en", receivedConfig.TranscriptionConfig.Language)
	}
	if receivedConfig.TranscriptionConfig.OperatingPoint != "enhanced" {
		t.Errorf("received OperatingPoint: expected %q, got %q", "enhanced", receivedConfig.TranscriptionConfig.OperatingPoint)
	}
	if receivedConfig.TranscriptionConfig.Diarization != "speaker" {
		t.Errorf("received Diarization: expected %q, got %q", "speaker", receivedConfig.TranscriptionConfig.Diarization)
	}
	if !receivedConfig.TranscriptionConfig.EnableEntities {
		t.Error("received EnableEntities: expected true")
	}
	if len(receivedConfig.TranscriptionConfig.AdditionalVocab) != 1 {
		t.Fatalf("received AdditionalVocab: expected 1, got %d", len(receivedConfig.TranscriptionConfig.AdditionalVocab))
	}
	if receivedConfig.TranscriptionConfig.AdditionalVocab[0].Content != "gnocchi" {
		t.Errorf("received AdditionalVocab[0].Content: expected %q, got %q", "gnocchi", receivedConfig.TranscriptionConfig.AdditionalVocab[0].Content)
	}
	if receivedConfig.SentimentAnalysisConfig == nil {
		t.Error("received SentimentAnalysisConfig: expected non-nil")
	}
	if receivedConfig.SummarizationConfig == nil {
		t.Error("received SummarizationConfig: expected non-nil")
	} else {
		if receivedConfig.SummarizationConfig.SummaryType != "bullets" {
			t.Errorf("received SummaryType: expected %q, got %q", "bullets", receivedConfig.SummarizationConfig.SummaryType)
		}
	}
	if receivedConfig.AutoChaptersConfig == nil {
		t.Error("received AutoChaptersConfig: expected non-nil")
	}
	if receivedConfig.TopicDetectionConfig == nil {
		t.Error("received TopicDetectionConfig: expected non-nil")
	} else if len(receivedConfig.TopicDetectionConfig.Topics) != 2 {
		t.Errorf("received Topics: expected 2, got %d", len(receivedConfig.TopicDetectionConfig.Topics))
	}
	if receivedConfig.TranslationConfig == nil {
		t.Error("received TranslationConfig: expected non-nil")
	} else if len(receivedConfig.TranslationConfig.TargetLanguages) != 2 {
		t.Errorf("received TargetLanguages: expected 2, got %d", len(receivedConfig.TranslationConfig.TargetLanguages))
	}
	if receivedConfig.AudioEventsConfig == nil {
		t.Error("received AudioEventsConfig: expected non-nil")
	}
	if len(receivedConfig.NotificationConfig) != 1 {
		t.Errorf("received NotificationConfig: expected 1, got %d", len(receivedConfig.NotificationConfig))
	}
	if receivedConfig.Tracking == nil {
		t.Error("received Tracking: expected non-nil")
	} else {
		if receivedConfig.Tracking.Title != "Test Job" {
			t.Errorf("received Tracking.Title: expected %q, got %q", "Test Job", receivedConfig.Tracking.Title)
		}
	}
}

// ---------- Mock server error handling tests ----------

func TestBatchE2E_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"error": "internal server error"}`)
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	_, err := bc.GetJobStatus(context.Background(), "test-job-123")
	if err == nil {
		t.Fatal("expected error on 500 response, got nil")
	}
}

func TestBatchE2E_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error": "unauthorized"}`)
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "bad-key"}
	bc := client.NewBatchClient(settings, auth)

	_, err := bc.SubmitJob(context.Background(), models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
	}, strings.NewReader("audio"), "test.wav")

	if err == nil {
		t.Fatal("expected error on 401 response, got nil")
	}
}

// ---------- Mock server: verify audio file is uploaded ----------

func TestBatchE2E_SubmitJobWithFileUpload(t *testing.T) {
	var receivedFilename string
	var receivedFileData []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/jobs" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		file, header, err := r.FormFile("data_file")
		if err != nil {
			http.Error(w, "missing data_file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		receivedFilename = header.Filename
		receivedFileData, _ = io.ReadAll(file)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "upload-job-123"})
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	audioContent := "fake audio content for testing"
	reader := strings.NewReader(audioContent)

	jobID, err := bc.SubmitJob(context.Background(), models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
	}, reader, "my-recording.wav")

	if err != nil {
		t.Fatalf("SubmitJob returned error: %v", err)
	}
	if jobID != "upload-job-123" {
		t.Errorf("jobID: expected %q, got %q", "upload-job-123", jobID)
	}
	if receivedFilename != "my-recording.wav" {
		t.Errorf("filename: expected %q, got %q", "my-recording.wav", receivedFilename)
	}
	if string(receivedFileData) != audioContent {
		t.Errorf("file data: expected %q, got %q", audioContent, string(receivedFileData))
	}
}

// ---------- Mock server: verify auth header ----------

func TestBatchE2E_AuthHeaderSent(t *testing.T) {
	var receivedAuthHeader string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuthHeader = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":     "test-job-123",
				"status": "done",
			},
		})
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "my-secret-api-key"}
	bc := client.NewBatchClient(settings, auth)

	_, err := bc.GetJobStatus(context.Background(), "test-job-123")
	if err != nil {
		t.Fatalf("GetJobStatus returned error: %v", err)
	}

	expectedAuth := "Bearer my-secret-api-key"
	if receivedAuthHeader != expectedAuth {
		t.Errorf("Authorization header: expected %q, got %q", expectedAuth, receivedAuthHeader)
	}
}

// ---------- buildBatchJobConfig JSON serialization test ----------

func TestBuildBatchJobConfig_JSONSerialization(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("operating-point", "enhanced")
	_ = cmd.Flags().Set("diarization", "speaker")
	_ = cmd.Flags().Set("sentiment", "true")
	_ = cmd.Flags().Set("enable-entities", "true")
	_ = cmd.Flags().Set("additional-vocab", "gnocchi:nyoki")
	_ = cmd.Flags().Set("notification-url", "https://hooks.example.com/done")
	_ = cmd.Flags().Set("tracking-title", "My Job")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("JSON marshal error: %v", err)
	}

	// Verify the JSON contains expected keys.
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("JSON unmarshal error: %v", err)
	}

	if _, ok := raw["type"]; !ok {
		t.Error("JSON missing \"type\" key")
	}
	if _, ok := raw["transcription_config"]; !ok {
		t.Error("JSON missing \"transcription_config\" key")
	}
	if _, ok := raw["sentiment_analysis_config"]; !ok {
		t.Error("JSON missing \"sentiment_analysis_config\" key (should be present when sentiment enabled)")
	}
	if _, ok := raw["notification_config"]; !ok {
		t.Error("JSON missing \"notification_config\" key")
	}
	if _, ok := raw["tracking"]; !ok {
		t.Error("JSON missing \"tracking\" key")
	}

	// Verify the transcription_config has the expected nested fields.
	tc, ok := raw["transcription_config"].(map[string]interface{})
	if !ok {
		t.Fatal("transcription_config is not a map")
	}
	if tc["language"] != "en" {
		t.Errorf("transcription_config.language: expected %q, got %v", "en", tc["language"])
	}
	if tc["operating_point"] != "enhanced" {
		t.Errorf("transcription_config.operating_point: expected %q, got %v", "enhanced", tc["operating_point"])
	}
	if tc["diarization"] != "speaker" {
		t.Errorf("transcription_config.diarization: expected %q, got %v", "speaker", tc["diarization"])
	}
}

func TestBuildBatchJobConfig_JSONOmitsNilFeatures(t *testing.T) {
	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("language", "en")

	config, err := buildBatchJobConfig(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("JSON marshal error: %v", err)
	}

	jsonStr := string(data)

	// These keys should NOT appear when features are disabled.
	absentKeys := []string{
		"sentiment_analysis_config",
		"summarization_config",
		"auto_chapters_config",
		"topic_detection_config",
		"translation_config",
		"audio_events_config",
		"tracking",
		"fetch_data",
	}

	for _, key := range absentKeys {
		if strings.Contains(jsonStr, key) {
			t.Errorf("JSON should not contain %q when feature is disabled, but it does: %s", key, jsonStr)
		}
	}
}

// ---------- Mock server: query parameters for list ----------

func TestBatchE2E_ListJobsWithParams(t *testing.T) {
	var receivedQuery string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jobs": []map[string]interface{}{},
		})
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	_, err := bc.ListJobs(context.Background(), 10, "2024-06-01T00:00:00Z")
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}

	if !strings.Contains(receivedQuery, "limit=10") {
		t.Errorf("expected query to contain \"limit=10\", got: %q", receivedQuery)
	}
	if !strings.Contains(receivedQuery, "created_before=2024-06-01T00:00:00Z") {
		t.Errorf("expected query to contain created_before, got: %q", receivedQuery)
	}
}

func TestBatchE2E_ListJobsNoParams(t *testing.T) {
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jobs": []map[string]interface{}{},
		})
	}))
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	_, err := bc.ListJobs(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("ListJobs returned error: %v", err)
	}

	// Should not have query parameters when limit=0 and createdBefore is empty.
	if strings.Contains(receivedPath, "?") {
		t.Errorf("expected no query params, got: %q", receivedPath)
	}
}

// ---------- RunE end-to-end tests ----------
//
// These tests exercise the actual cobra RunE functions (runBatchStatus,
// runBatchTranscript, runBatchList, runBatchDelete, runBatchSubmit,
// fetchAndOutputTranscript) against httptest mock servers.
//
// They rely on the saveAndClearFlags helper from config_test.go.

// setupRunnerTest saves global flags, sets the minimum required globals
// for a batch RunE function to work against the given server, and clears
// interfering env vars. It returns a restore function that must be deferred.
func setupRunnerTest(t *testing.T, serverURL string) func() {
	t.Helper()
	restore := saveAndClearFlags()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	flagAPIKey = "test-key"
	flagBatchURL = serverURL + "/v2"
	flagConfig = "/tmp/nonexistent-speechmatics-config.yaml"

	return restore
}

func TestRunBatchStatus_E2E(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchStatusCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")

	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchStatus returned unexpected error: %v", err)
	}
}

func TestRunBatchStatus_JSON(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagOutput = "json"

	cmd := batchStatusCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchStatus returned unexpected error: %v", err)
		}
	})

	// Verify the output is valid JSON containing the job ID.
	if !strings.Contains(output, "test-job-123") {
		t.Errorf("expected JSON output to contain job ID, got: %s", output)
	}
	if !strings.Contains(output, "done") {
		t.Errorf("expected JSON output to contain status \"done\", got: %s", output)
	}

	// Verify it parses as valid JSON.
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}
}

func TestRunBatchStatus_Table(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagOutput = "" // text/table mode

	cmd := batchStatusCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchStatus returned unexpected error: %v", err)
		}
	})

	// Table output should contain the column headers.
	if !strings.Contains(output, "ID") {
		t.Errorf("expected table output to contain \"ID\" header, got: %s", output)
	}
	if !strings.Contains(output, "STATUS") {
		t.Errorf("expected table output to contain \"STATUS\" header, got: %s", output)
	}
	if !strings.Contains(output, "test-job-123") {
		t.Errorf("expected table output to contain job ID, got: %s", output)
	}
}

func TestRunBatchTranscript_JSON(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchTranscriptCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("format", "json")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchTranscript returned unexpected error: %v", err)
		}
	})

	// Verify valid JSON output.
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}
	if _, ok := raw["format"]; !ok {
		t.Error("expected JSON output to contain \"format\" key")
	}
	if _, ok := raw["results"]; !ok {
		t.Error("expected JSON output to contain \"results\" key")
	}
}

func TestRunBatchTranscript_Text(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchTranscriptCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("format", "text")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchTranscript returned unexpected error: %v", err)
		}
	})

	expected := "Hello, this is a test transcript."
	if !strings.Contains(output, expected) {
		t.Errorf("expected text output to contain %q, got: %q", expected, output)
	}
}

func TestRunBatchTranscript_SRT(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchTranscriptCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("format", "srt")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchTranscript returned unexpected error: %v", err)
		}
	})

	if !strings.Contains(output, "00:00:00,000") {
		t.Errorf("expected SRT output to contain timestamps, got: %q", output)
	}
	if !strings.Contains(output, "Hello, this is a test transcript.") {
		t.Errorf("expected SRT output to contain transcript text, got: %q", output)
	}
}

func TestRunBatchList_E2E(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchListCmd
	// Reset flags to defaults.
	_ = cmd.Flags().Set("limit", "0")
	_ = cmd.Flags().Set("created-before", "")

	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchList returned unexpected error: %v", err)
	}
}

func TestRunBatchList_JSON(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagOutput = "json"

	cmd := batchListCmd
	_ = cmd.Flags().Set("limit", "0")
	_ = cmd.Flags().Set("created-before", "")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchList returned unexpected error: %v", err)
		}
	})

	// Verify valid JSON array output.
	var raw []interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &raw); err != nil {
		t.Fatalf("output is not valid JSON array: %v\noutput: %s", err, output)
	}
	if len(raw) != 2 {
		t.Errorf("expected 2 jobs in JSON output, got %d", len(raw))
	}
}

func TestRunBatchList_Table(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagOutput = "" // text/table mode

	cmd := batchListCmd
	_ = cmd.Flags().Set("limit", "0")
	_ = cmd.Flags().Set("created-before", "")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchList returned unexpected error: %v", err)
		}
	})

	// Table output should contain the column headers and both job IDs.
	if !strings.Contains(output, "ID") {
		t.Errorf("expected table output to contain \"ID\" header, got: %s", output)
	}
	if !strings.Contains(output, "test-job-123") {
		t.Errorf("expected table output to contain first job ID, got: %s", output)
	}
	if !strings.Contains(output, "test-job-456") {
		t.Errorf("expected table output to contain second job ID, got: %s", output)
	}
}

func TestRunBatchDelete_E2E(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchDeleteCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("force", "false")

	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchDelete returned unexpected error: %v", err)
	}
}

func TestRunBatchDelete_Force(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := batchDeleteCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("force", "true")

	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchDelete (force) returned unexpected error: %v", err)
	}
}

func TestRunBatchDelete_Quiet(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagQuiet = true

	cmd := batchDeleteCmd
	_ = cmd.Flags().Set("job-id", "test-job-123")
	_ = cmd.Flags().Set("force", "false")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchDelete returned unexpected error: %v", err)
		}
	})

	trimmed := strings.TrimSpace(output)
	if trimmed != "test-job-123" {
		t.Errorf("expected quiet output to be job ID %q, got %q", "test-job-123", trimmed)
	}
}

func TestRunBatchSubmit_WithFile(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	// Create a temporary audio file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data for submit test"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())

	// Note: In non-terminal, non-quiet mode, printStatus writes to stderr
	// (and is suppressed when not a terminal). So we verify no error and
	// capture stderr for the status message.
	stderrOutput := captureStderr(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchSubmit returned unexpected error: %v", err)
		}
	})

	// printStatus is suppressed when stdout is not a terminal, so stderr
	// may be empty. The key assertion is that the function ran without error.
	_ = stderrOutput
}

func TestRunBatchSubmit_WithURL(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-url", "https://example.com/audio.wav")

	// In non-terminal mode, printStatus is suppressed. The key assertion is
	// that the function completes without error (successful submission).
	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchSubmit returned unexpected error: %v", err)
	}
}

func TestRunBatchSubmit_Quiet(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagQuiet = true

	// Create a temporary audio file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchSubmit returned unexpected error: %v", err)
		}
	})

	// In quiet mode, only the job ID should be printed.
	trimmed := strings.TrimSpace(output)
	if trimmed != "test-job-123" {
		t.Errorf("expected quiet output to be just job ID %q, got %q", "test-job-123", trimmed)
	}
}

func TestRunBatchSubmit_WithFetchAuthHeaders(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-url", "https://example.com/audio.wav")
	_ = cmd.Flags().Set("fetch-auth-header", "Authorization: Bearer abc123")

	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("runBatchSubmit returned unexpected error: %v", err)
	}
}

func TestRunBatchSubmit_Wait(t *testing.T) {
	// Create a mock server that transitions from "running" to "done" on the
	// second status poll, then serves a transcript.
	callCount := 0

	mux := http.NewServeMux()

	// POST /v2/jobs - submit.
	mux.HandleFunc("/v2/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "wait-job-123"})
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// GET /v2/jobs/wait-job-123 - status (first call returns running, second returns done).
	mux.HandleFunc("/v2/jobs/wait-job-123", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		status := "running"
		if callCount >= 2 {
			status = "done"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":         "wait-job-123",
				"status":     status,
				"created_at": "2024-01-01T00:00:00Z",
				"data_name":  "test.wav",
				"duration":   5.0,
			},
		})
	})

	// GET /v2/jobs/wait-job-123/transcript - transcript.
	mux.HandleFunc("/v2/jobs/wait-job-123/transcript", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "Waited transcript output")
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	restore := setupRunnerTest(t, server.URL)
	defer restore()

	// Create a temporary audio file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())
	_ = cmd.Flags().Set("wait", "true")
	_ = cmd.Flags().Set("format", "text")
	_ = cmd.Flags().Set("poll-interval", "50ms")
	_ = cmd.Flags().Set("timeout", "5s")

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchSubmit --wait returned unexpected error: %v", err)
		}
	})

	if !strings.Contains(output, "Waited transcript output") {
		t.Errorf("expected transcript output, got: %q", output)
	}
}

func TestRunBatchSubmit_WaitRejected(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/v2/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "rejected-job"})
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/v2/jobs/rejected-job", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":     "rejected-job",
				"status": "rejected",
			},
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	restore := setupRunnerTest(t, server.URL)
	defer restore()

	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())
	_ = cmd.Flags().Set("wait", "true")
	_ = cmd.Flags().Set("poll-interval", "50ms")
	_ = cmd.Flags().Set("timeout", "2s")

	err = cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected error for rejected job, got nil")
	}
	if !strings.Contains(err.Error(), "rejected") {
		t.Errorf("expected error to mention 'rejected', got: %q", err.Error())
	}
}

func TestRunBatchSubmit_WaitDeleted(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/v2/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "deleted-job"})
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/v2/jobs/deleted-job", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":     "deleted-job",
				"status": "deleted",
			},
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	restore := setupRunnerTest(t, server.URL)
	defer restore()

	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())
	_ = cmd.Flags().Set("wait", "true")
	_ = cmd.Flags().Set("poll-interval", "50ms")
	_ = cmd.Flags().Set("timeout", "2s")

	err = cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected error for deleted job, got nil")
	}
	if !strings.Contains(err.Error(), "deleted") {
		t.Errorf("expected error to mention 'deleted', got: %q", err.Error())
	}
}

func TestRunBatchSubmit_WaitTimeout(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/v2/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "timeout-job"})
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// Always return "running" status to trigger a timeout.
	mux.HandleFunc("/v2/jobs/timeout-job", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job": map[string]interface{}{
				"id":     "timeout-job",
				"status": "running",
			},
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	restore := setupRunnerTest(t, server.URL)
	defer restore()

	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())
	_ = cmd.Flags().Set("wait", "true")
	_ = cmd.Flags().Set("poll-interval", "50ms")
	_ = cmd.Flags().Set("timeout", "200ms")

	err = cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected error to mention 'timed out', got: %q", err.Error())
	}
}

func TestRunBatchSubmit_Verbose(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := setupRunnerTest(t, server.URL)
	defer restore()

	flagVerbose = true

	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())

	stderrOutput := captureStderr(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchSubmit returned unexpected error: %v", err)
		}
	})

	if !strings.Contains(stderrOutput, "[DEBUG]") {
		t.Errorf("expected verbose output to contain [DEBUG], got: %q", stderrOutput)
	}
}

func TestRunBatchSubmit_NoAuth(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// No API key set -- should fail.
	flagConfig = "/tmp/nonexistent-speechmatics-config.yaml"

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", "/tmp/nonexistent.wav")

	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected error when no API key is available, got nil")
	}
	if !strings.Contains(err.Error(), "API key") {
		t.Errorf("expected error to mention API key, got: %q", err.Error())
	}
}

// TestFetchAndOutputTranscript_JSON tests the fetchAndOutputTranscript helper
// with JSON format.
func TestFetchAndOutputTranscript_JSON(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("format", "json")

	output := captureStdout(t, func() {
		err := fetchAndOutputTranscript(context.Background(), bc, "test-job-123", cmd)
		if err != nil {
			t.Fatalf("fetchAndOutputTranscript returned unexpected error: %v", err)
		}
	})

	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}
	if _, ok := raw["results"]; !ok {
		t.Error("expected JSON output to contain \"results\" key")
	}
}

// TestFetchAndOutputTranscript_Text tests the fetchAndOutputTranscript helper
// with text format.
func TestFetchAndOutputTranscript_Text(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("format", "text")

	output := captureStdout(t, func() {
		err := fetchAndOutputTranscript(context.Background(), bc, "test-job-123", cmd)
		if err != nil {
			t.Fatalf("fetchAndOutputTranscript returned unexpected error: %v", err)
		}
	})

	if !strings.Contains(output, "Hello, this is a test transcript.") {
		t.Errorf("expected text transcript in output, got: %q", output)
	}
}

// TestFetchAndOutputTranscript_SRT tests the fetchAndOutputTranscript helper
// with SRT format.
func TestFetchAndOutputTranscript_SRT(t *testing.T) {
	server := newBatchMockServer(t)
	defer server.Close()

	settings := client.ConnectionSettings{BatchURL: server.URL + "/v2"}
	auth := &client.APIKeyAuth{APIKey: "test-key"}
	bc := client.NewBatchClient(settings, auth)

	cmd := newTestSubmitCmd()
	_ = cmd.Flags().Set("format", "srt")

	output := captureStdout(t, func() {
		err := fetchAndOutputTranscript(context.Background(), bc, "test-job-123", cmd)
		if err != nil {
			t.Fatalf("fetchAndOutputTranscript returned unexpected error: %v", err)
		}
	})

	if !strings.Contains(output, "00:00:00,000") {
		t.Errorf("expected SRT timestamps in output, got: %q", output)
	}
	if !strings.Contains(output, "Hello, this is a test transcript.") {
		t.Errorf("expected SRT transcript text in output, got: %q", output)
	}
}

// ---------- Appliance mode tests ----------

func TestRunBatchSubmit_ApplianceMode(t *testing.T) {
	// Create a mock server that accepts POST /v2/jobs without checking auth.
	var receivedAuthHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuthHeader = r.Header.Get("Authorization")
		if r.Method == http.MethodPost && r.URL.Path == "/v2/jobs" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "appliance-job-001"})
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	// Set appliance mode -- no API key needed.
	flagAppliance = true
	flagBatchURL = server.URL + "/v2"
	flagConfig = "/tmp/nonexistent-speechmatics-config.yaml"
	flagQuiet = true

	// Create a temporary audio file.
	tmpFile, err := os.CreateTemp(t.TempDir(), "test-audio-*.wav")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	_, _ = tmpFile.Write([]byte("fake audio data for appliance test"))
	tmpFile.Close()

	cmd := newTestSubmitCmd()
	cmd.RunE = runBatchSubmit
	_ = cmd.Flags().Set("language", "en")
	_ = cmd.Flags().Set("audio-file", tmpFile.Name())

	output := captureStdout(t, func() {
		err := cmd.RunE(cmd, nil)
		if err != nil {
			t.Fatalf("runBatchSubmit with --appliance returned unexpected error: %v", err)
		}
	})

	// Verify no Authorization header was sent (NoAuth).
	if receivedAuthHeader != "" {
		t.Errorf("expected no Authorization header in appliance mode, got %q", receivedAuthHeader)
	}

	// In appliance mode with quiet output, a client-generated job ID is printed.
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		t.Error("expected a job ID in output, got empty string")
	}
	// The client generates its own job ID in appliance mode, so it won't
	// match the server response. Just verify it's a non-empty string.
}

func TestResolveAuth_ApplianceMode(t *testing.T) {
	restore := saveAndClearFlags()
	defer restore()

	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	flagAppliance = true
	flagBatchURL = "http://localhost:9000/v2"
	flagConfig = "/tmp/nonexistent-speechmatics-config.yaml"

	cfg := &Config{}
	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		t.Fatalf("resolveAuth returned unexpected error: %v", err)
	}

	// Auth should be NoAuth.
	if _, ok := auth.(*client.NoAuth); !ok {
		t.Errorf("expected *client.NoAuth, got %T", auth)
	}

	// Batch URL should be resolved.
	if settings.BatchURL != "http://localhost:9000/v2" {
		t.Errorf("expected BatchURL %q, got %q", "http://localhost:9000/v2", settings.BatchURL)
	}
}
