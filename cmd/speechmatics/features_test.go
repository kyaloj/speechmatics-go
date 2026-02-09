package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jsgoecke/speechmatics-go/models"
)

// mockFeaturesResponse is the JSON response served by the mock server for the
// feature discovery endpoint.
const mockFeaturesResponse = `{
	"batch": {
		"en": {
			"diarization": ["speaker", "channel"],
			"features": ["sentiment_analysis", "summarization", "topics"],
			"translation_pairs": ["es", "fr"]
		},
		"fr": {
			"diarization": ["speaker"],
			"features": ["sentiment_analysis"],
			"translation_pairs": ["en"]
		}
	},
	"realtime": {
		"en": {
			"diarization": ["speaker"],
			"features": ["translation"],
			"translation_pairs": ["es"]
		}
	}
}`

// newFeaturesTestServer creates a test HTTP server that serves the mock
// features discovery response on GET /v1/discovery/features.
func newFeaturesTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/discovery/features" {
			t.Errorf("unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected request method: %s", r.Method)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockFeaturesResponse))
	}))
}

// saveFeaturesFlags saves global flag state and returns a restore function.
func saveFeaturesFlags(t *testing.T) func() {
	t.Helper()
	oldAPIKey := flagAPIKey
	oldBatchURL := flagBatchURL
	oldRTURL := flagRTURL
	oldAuthMode := flagAuthMode
	oldConfig := flagConfig
	oldOutput := flagOutput
	oldQuiet := flagQuiet
	oldVerbose := flagVerbose
	return func() {
		flagAPIKey = oldAPIKey
		flagBatchURL = oldBatchURL
		flagRTURL = oldRTURL
		flagAuthMode = oldAuthMode
		flagConfig = oldConfig
		flagOutput = oldOutput
		flagQuiet = oldQuiet
		flagVerbose = oldVerbose
	}
}

// TestFeaturesCommandStructure verifies that the features command is registered
// on the root command and has the expected --language flag.
func TestFeaturesCommandStructure(t *testing.T) {
	// Verify the features command exists on the root command.
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "features" {
			found = true

			// Verify --language flag exists.
			langFlag := cmd.Flags().Lookup("language")
			if langFlag == nil {
				t.Fatal("features command missing --language flag")
			}
			if langFlag.DefValue != "" {
				t.Errorf("expected --language default to be empty, got %q", langFlag.DefValue)
			}
			break
		}
	}
	if !found {
		t.Fatal("features command not found on root command")
	}
}

// TestRunFeatures_JSON verifies that runFeatures produces valid JSON output
// containing the expected features data when flagOutput is "json".
func TestRunFeatures_JSON(t *testing.T) {
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	restore := saveFeaturesFlags(t)
	defer restore()

	server := newFeaturesTestServer(t)
	defer server.Close()

	// Configure flags to use the test server.
	flagAPIKey = "test-key"
	flagBatchURL = server.URL + "/v2"
	flagConfig = t.TempDir() + "/nonexistent.yaml"
	flagOutput = "json"
	flagQuiet = true

	output := captureStdout(t, func() {
		err := featuresCmd.RunE(featuresCmd, nil)
		if err != nil {
			t.Fatalf("runFeatures returned unexpected error: %v", err)
		}
	})

	// Verify the output is valid JSON.
	var features models.DiscoveryFeatures
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &features); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}

	// Verify batch languages are present.
	if _, ok := features.Batch["en"]; !ok {
		t.Error("expected batch features for 'en'")
	}
	if _, ok := features.Batch["fr"]; !ok {
		t.Error("expected batch features for 'fr'")
	}

	// Verify realtime languages are present.
	if _, ok := features.Realtime["en"]; !ok {
		t.Error("expected realtime features for 'en'")
	}

	// Verify specific feature values.
	enBatch := features.Batch["en"]
	if len(enBatch.Diarization) != 2 {
		t.Errorf("expected 2 diarization modes for en batch, got %d", len(enBatch.Diarization))
	}
	if len(enBatch.Features) != 3 {
		t.Errorf("expected 3 features for en batch, got %d", len(enBatch.Features))
	}
	if len(enBatch.TranslationPairs) != 2 {
		t.Errorf("expected 2 translation pairs for en batch, got %d", len(enBatch.TranslationPairs))
	}
}

// TestRunFeatures_Text verifies that runFeatures produces a formatted text
// table containing the expected headers and data rows.
func TestRunFeatures_Text(t *testing.T) {
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	restore := saveFeaturesFlags(t)
	defer restore()

	server := newFeaturesTestServer(t)
	defer server.Close()

	flagAPIKey = "test-key"
	flagBatchURL = server.URL + "/v2"
	flagConfig = t.TempDir() + "/nonexistent.yaml"
	flagOutput = "text"
	flagQuiet = true

	output := captureStdout(t, func() {
		err := featuresCmd.RunE(featuresCmd, nil)
		if err != nil {
			t.Fatalf("runFeatures returned unexpected error: %v", err)
		}
	})

	// Verify table headers are present.
	for _, header := range []string{"LANGUAGE", "MODE", "DIARIZATION", "FEATURES", "TRANSLATIONS"} {
		if !strings.Contains(output, header) {
			t.Errorf("expected header %q in text output, not found.\noutput: %s", header, output)
		}
	}

	// Verify language data rows are present.
	if !strings.Contains(output, "en") {
		t.Errorf("expected language 'en' in output.\noutput: %s", output)
	}
	if !strings.Contains(output, "fr") {
		t.Errorf("expected language 'fr' in output.\noutput: %s", output)
	}

	// Verify mode labels are present.
	if !strings.Contains(output, "batch") {
		t.Errorf("expected mode 'batch' in output.\noutput: %s", output)
	}
	if !strings.Contains(output, "realtime") {
		t.Errorf("expected mode 'realtime' in output.\noutput: %s", output)
	}

	// Verify feature values appear.
	if !strings.Contains(output, "sentiment_analysis") {
		t.Errorf("expected 'sentiment_analysis' in output.\noutput: %s", output)
	}
	if !strings.Contains(output, "speaker") {
		t.Errorf("expected 'speaker' in output.\noutput: %s", output)
	}

	// Verify separator line exists.
	lines := strings.Split(output, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines in table output, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "---") {
		t.Errorf("expected separator line with dashes, got: %q", lines[1])
	}

	// Verify we have the expected number of data rows (2 batch + 1 realtime = 3).
	nonEmpty := 0
	for _, l := range lines {
		if l != "" {
			nonEmpty++
		}
	}
	expectedLines := 1 + 1 + 3 // header + separator + 3 data rows
	if nonEmpty != expectedLines {
		t.Errorf("expected %d non-empty lines, got %d\noutput: %s", expectedLines, nonEmpty, output)
	}
}

// TestRunFeatures_LanguageFilter verifies that the --language flag filters
// the output to only show the specified language.
func TestRunFeatures_LanguageFilter(t *testing.T) {
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	restore := saveFeaturesFlags(t)
	defer restore()

	server := newFeaturesTestServer(t)
	defer server.Close()

	flagAPIKey = "test-key"
	flagBatchURL = server.URL + "/v2"
	flagConfig = t.TempDir() + "/nonexistent.yaml"
	flagOutput = "json"
	flagQuiet = true

	// Set the --language flag on the command.
	featuresCmd.Flags().Set("language", "en")
	defer featuresCmd.Flags().Set("language", "")

	output := captureStdout(t, func() {
		err := featuresCmd.RunE(featuresCmd, nil)
		if err != nil {
			t.Fatalf("runFeatures returned unexpected error: %v", err)
		}
	})

	// Verify the output is valid JSON.
	var features models.DiscoveryFeatures
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &features); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}

	// Verify only "en" is present in batch.
	if _, ok := features.Batch["en"]; !ok {
		t.Error("expected batch features for 'en'")
	}
	if _, ok := features.Batch["fr"]; ok {
		t.Error("expected 'fr' to be filtered out from batch features")
	}

	// Verify only "en" is present in realtime.
	if _, ok := features.Realtime["en"]; !ok {
		t.Error("expected realtime features for 'en'")
	}

	// Verify the batch en features are correct.
	enBatch := features.Batch["en"]
	if len(enBatch.Features) != 3 {
		t.Errorf("expected 3 features for en batch, got %d", len(enBatch.Features))
	}

	// Test filtering with a language that only exists in batch.
	featuresCmd.Flags().Set("language", "fr")
	defer featuresCmd.Flags().Set("language", "")

	output2 := captureStdout(t, func() {
		err := featuresCmd.RunE(featuresCmd, nil)
		if err != nil {
			t.Fatalf("runFeatures returned unexpected error: %v", err)
		}
	})

	var features2 models.DiscoveryFeatures
	if err := json.Unmarshal([]byte(strings.TrimSpace(output2)), &features2); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output2)
	}

	// French should appear in batch but not realtime.
	if _, ok := features2.Batch["fr"]; !ok {
		t.Error("expected batch features for 'fr'")
	}
	if len(features2.Realtime) != 0 {
		t.Errorf("expected empty realtime map for 'fr' filter, got %d entries", len(features2.Realtime))
	}
}

// TestRunFeatures_LanguageFilter_NotFound verifies that filtering by a
// non-existent language produces an appropriate message on stderr.
func TestRunFeatures_LanguageFilter_NotFound(t *testing.T) {
	t.Setenv("SPEECHMATICS_API_KEY", "")
	t.Setenv("SPEECHMATICS_BATCH_URL", "")
	t.Setenv("SPEECHMATICS_RT_URL", "")

	restore := saveFeaturesFlags(t)
	defer restore()

	server := newFeaturesTestServer(t)
	defer server.Close()

	flagAPIKey = "test-key"
	flagBatchURL = server.URL + "/v2"
	flagConfig = t.TempDir() + "/nonexistent.yaml"
	flagOutput = "json"
	flagQuiet = true

	featuresCmd.Flags().Set("language", "zz")
	defer featuresCmd.Flags().Set("language", "")

	var stderrOutput string
	captureStdout(t, func() {
		stderrOutput = captureStderr(t, func() {
			err := featuresCmd.RunE(featuresCmd, nil)
			if err != nil {
				t.Fatalf("runFeatures returned unexpected error: %v", err)
			}
		})
	})

	if !strings.Contains(stderrOutput, "zz") {
		t.Errorf("expected stderr message mentioning 'zz', got: %q", stderrOutput)
	}
}
