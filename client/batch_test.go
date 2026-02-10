package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/jsgoecke/speechmatics-go/models"
)

// mockAuth implements the AuthProvider interface for testing.
type mockAuth struct {
	token string
	err   error
}

func (m *mockAuth) GetToken(ctx context.Context) (string, error) {
	return m.token, m.err
}

func TestBatchClient_SubmitJob(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify method and path.
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/jobs" {
			t.Errorf("expected /jobs, got %s", r.URL.Path)
		}

		// Verify authorization header.
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("expected 'Bearer test-token', got '%s'", auth)
		}

		// Verify content type is multipart.
		contentType := r.Header.Get("Content-Type")
		mediaType, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatalf("failed to parse content type: %v", err)
		}
		if mediaType != "multipart/form-data" {
			t.Errorf("expected multipart/form-data, got %s", mediaType)
		}

		// Parse multipart form to verify parts.
		reader := multipart.NewReader(r.Body, params["boundary"])

		// First part should be config.
		configPart, err := reader.NextPart()
		if err != nil {
			t.Fatalf("failed to read config part: %v", err)
		}
		if configPart.FormName() != "config" {
			t.Errorf("expected form name 'config', got '%s'", configPart.FormName())
		}
		configData, _ := io.ReadAll(configPart)
		if len(configData) == 0 {
			t.Error("config part is empty")
		}

		// Second part should be data_file.
		dataPart, err := reader.NextPart()
		if err != nil {
			t.Fatalf("failed to read data_file part: %v", err)
		}
		if dataPart.FormName() != "data_file" {
			t.Errorf("expected form name 'data_file', got '%s'", dataPart.FormName())
		}
		if dataPart.FileName() != "test.wav" {
			t.Errorf("expected filename 'test.wav', got '%s'", dataPart.FileName())
		}
		audioData, _ := io.ReadAll(dataPart)
		if string(audioData) != "fake-audio-data" {
			t.Errorf("expected 'fake-audio-data', got '%s'", string(audioData))
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "job-123"})
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	jobID, err := client.SubmitJob(context.Background(), config, strings.NewReader("fake-audio-data"), "test.wav")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jobID != "job-123" {
		t.Errorf("expected job ID 'job-123', got '%s'", jobID)
	}
}

func TestBatchClient_SubmitJobFromURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/jobs" {
			t.Errorf("expected /jobs, got %s", r.URL.Path)
		}

		// Parse multipart to verify only config part exists (no data_file).
		contentType := r.Header.Get("Content-Type")
		_, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatalf("failed to parse content type: %v", err)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])

		// First part should be config.
		configPart, err := reader.NextPart()
		if err != nil {
			t.Fatalf("failed to read config part: %v", err)
		}
		if configPart.FormName() != "config" {
			t.Errorf("expected form name 'config', got '%s'", configPart.FormName())
		}

		// There should be no second part.
		_, err = reader.NextPart()
		if err != io.EOF {
			t.Error("expected no data_file part, but found additional part")
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "job-456"})
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
		FetchData: &models.FetchData{
			URL: "https://example.com/audio.wav",
		},
	}

	jobID, err := client.SubmitJobFromURL(context.Background(), config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jobID != "job-456" {
		t.Errorf("expected job ID 'job-456', got '%s'", jobID)
	}
}

func TestBatchClient_SubmitJob_ConfigJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType := r.Header.Get("Content-Type")
		_, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatalf("failed to parse content type: %v", err)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])

		// Read config part.
		configPart, err := reader.NextPart()
		if err != nil {
			t.Fatalf("failed to read config part: %v", err)
		}

		configData, _ := io.ReadAll(configPart)

		// Verify the JSON has correct nesting with transcription_config.
		var parsed map[string]interface{}
		if err := json.Unmarshal(configData, &parsed); err != nil {
			t.Fatalf("failed to parse config JSON: %v", err)
		}

		// Check top-level type field.
		if parsed["type"] != "transcription" {
			t.Errorf("expected type 'transcription', got '%v'", parsed["type"])
		}

		// Check nested transcription_config.
		tc, ok := parsed["transcription_config"].(map[string]interface{})
		if !ok {
			t.Fatalf("transcription_config is not an object: %v", parsed["transcription_config"])
		}
		if tc["language"] != "en" {
			t.Errorf("expected language 'en', got '%v'", tc["language"])
		}
		if tc["operating_point"] != "enhanced" {
			t.Errorf("expected operating_point 'enhanced', got '%v'", tc["operating_point"])
		}
		if tc["diarization"] != "speaker" {
			t.Errorf("expected diarization 'speaker', got '%v'", tc["diarization"])
		}

		// Check that sentiment_analysis_config is present (as empty object).
		if _, ok := parsed["sentiment_analysis_config"]; !ok {
			t.Error("expected sentiment_analysis_config to be present")
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "job-789"})
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language:       "en",
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
		},
		SentimentAnalysisConfig: &models.SentimentAnalysisConfig{},
	}

	_, err := client.SubmitJob(context.Background(), config, strings.NewReader("audio"), "test.wav")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBatchClient_GetJobStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123" {
			t.Errorf("expected /jobs/job-123, got %s", r.URL.Path)
		}

		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("expected 'Bearer test-token', got '%s'", auth)
		}

		// Return a nested job response.
		resp := map[string]interface{}{
			"job": map[string]interface{}{
				"id":         "job-123",
				"created_at": "2024-01-15T10:30:00Z",
				"data_name":  "recording.wav",
				"duration":   120.5,
				"status":     "done",
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	job, err := client.GetJobStatus(context.Background(), "job-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job.ID != "job-123" {
		t.Errorf("expected ID 'job-123', got '%s'", job.ID)
	}
	if job.Status != "done" {
		t.Errorf("expected status 'done', got '%s'", job.Status)
	}
	if job.Duration != 120.5 {
		t.Errorf("expected duration 120.5, got %f", job.Duration)
	}
	if job.DataName != "recording.wav" {
		t.Errorf("expected data_name 'recording.wav', got '%s'", job.DataName)
	}
	if job.CreatedAt != "2024-01-15T10:30:00Z" {
		t.Errorf("expected created_at '2024-01-15T10:30:00Z', got '%s'", job.CreatedAt)
	}
}

func TestBatchClient_GetTranscriptionResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123/transcript" {
			t.Errorf("expected /jobs/job-123/transcript, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("format") != "json-v2" {
			t.Errorf("expected format=json-v2, got %s", r.URL.Query().Get("format"))
		}

		resp := models.TranscriptResult{
			Format: "2.9",
			Job: models.JobInfo{
				ID:     "job-123",
				Status: "done",
			},
			Results: []models.ResultItem{
				{
					Type:      "word",
					StartTime: 0.5,
					EndTime:   1.0,
					Alternatives: []models.Alternative{
						{
							Confidence: 0.99,
							Content:    "hello",
							Speaker:    "S1",
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	result, err := client.GetTranscriptionResult(context.Background(), "job-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Format != "2.9" {
		t.Errorf("expected format '2.9', got '%s'", result.Format)
	}
	if result.Job.ID != "job-123" {
		t.Errorf("expected job ID 'job-123', got '%s'", result.Job.ID)
	}
	if len(result.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result.Results))
	}
	if result.Results[0].Type != "word" {
		t.Errorf("expected result type 'word', got '%s'", result.Results[0].Type)
	}
	if result.Results[0].Alternatives[0].Content != "hello" {
		t.Errorf("expected content 'hello', got '%s'", result.Results[0].Alternatives[0].Content)
	}
	if result.Results[0].Alternatives[0].Speaker != "S1" {
		t.Errorf("expected speaker 'S1', got '%s'", result.Results[0].Alternatives[0].Speaker)
	}
}

func TestBatchClient_ListJobs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/jobs" {
			t.Errorf("expected /jobs, got %s", r.URL.Path)
		}

		// Verify query params are present.
		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("expected limit=10, got '%s'", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("created_before") != "2024-01-15T00:00:00Z" {
			t.Errorf("expected created_before=2024-01-15T00:00:00Z, got '%s'", r.URL.Query().Get("created_before"))
		}

		resp := map[string]interface{}{
			"jobs": []map[string]interface{}{
				{"id": "job-1", "status": "done"},
				{"id": "job-2", "status": "running"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	jobs, err := client.ListJobs(context.Background(), 10, "2024-01-15T00:00:00Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].ID != "job-1" {
		t.Errorf("expected first job ID 'job-1', got '%s'", jobs[0].ID)
	}
	if jobs[1].ID != "job-2" {
		t.Errorf("expected second job ID 'job-2', got '%s'", jobs[1].ID)
	}
}

func TestBatchClient_ListJobs_NoParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/jobs" {
			t.Errorf("expected /jobs, got %s", r.URL.Path)
		}

		// Verify no query params are present.
		if r.URL.RawQuery != "" {
			t.Errorf("expected no query params, got '%s'", r.URL.RawQuery)
		}

		resp := map[string]interface{}{
			"jobs": []map[string]interface{}{},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	jobs, err := client.ListJobs(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs, got %d", len(jobs))
	}
}

func TestBatchClient_DeleteJob(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123" {
			t.Errorf("expected /jobs/job-123, got %s", r.URL.Path)
		}

		// Verify no force param.
		if r.URL.Query().Get("force") != "" {
			t.Errorf("expected no force param, got '%s'", r.URL.Query().Get("force"))
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	err := client.DeleteJob(context.Background(), "job-123", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBatchClient_DeleteJob_Force(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123" {
			t.Errorf("expected /jobs/job-123, got %s", r.URL.Path)
		}

		// Verify force=true param.
		if r.URL.Query().Get("force") != "true" {
			t.Errorf("expected force=true, got '%s'", r.URL.Query().Get("force"))
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	err := client.DeleteJob(context.Background(), "job-123", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBatchClient_GetTranscriptionText(t *testing.T) {
	expectedText := "Hello world. This is a test transcription."

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123/transcript" {
			t.Errorf("expected /jobs/job-123/transcript, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("format") != "txt" {
			t.Errorf("expected format=txt, got '%s'", r.URL.Query().Get("format"))
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(expectedText))
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	text, err := client.GetTranscriptionText(context.Background(), "job-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != expectedText {
		t.Errorf("expected '%s', got '%s'", expectedText, text)
	}
}

func TestBatchClient_GetTranscriptionSRT(t *testing.T) {
	expectedSRT := "1\n00:00:00,500 --> 00:00:01,000\nHello world.\n\n2\n00:00:01,200 --> 00:00:02,500\nThis is a test.\n"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/jobs/job-123/transcript" {
			t.Errorf("expected /jobs/job-123/transcript, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("format") != "srt" {
			t.Errorf("expected format=srt, got '%s'", r.URL.Query().Get("format"))
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(expectedSRT))
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	srt, err := client.GetTranscriptionSRT(context.Background(), "job-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if srt != expectedSRT {
		t.Errorf("expected SRT content, got '%s'", srt)
	}
}

func TestBatchClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"not authorized","detail":"Invalid API key"}`))
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "bad-token"},
	)

	_, err := client.GetJobStatus(context.Background(), "job-123")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", apiErr.StatusCode)
	}
	if apiErr.Message == "" {
		t.Error("expected non-empty error message")
	}
}

func TestBatchClient_APIError429(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"rate limit exceeded","detail":"Too many requests"}`))
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&mockAuth{token: "test-token"},
	)

	_, err := client.ListJobs(context.Background(), 0, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", apiErr.StatusCode)
	}
}

func TestBatchClient_SubmitJob_ApplianceMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify no Authorization header is present.
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected no Authorization header in appliance mode, got %q", auth)
		}

		// Verify method and path.
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/jobs" {
			t.Errorf("expected /jobs, got %s", r.URL.Path)
		}

		// Parse multipart form.
		contentType := r.Header.Get("Content-Type")
		_, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatalf("failed to parse content type: %v", err)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])

		partNames := make(map[string]bool)
		var jobInfoData []byte

		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("failed to read part: %v", err)
			}
			name := part.FormName()
			partNames[name] = true

			if name == "job_info" {
				jobInfoData, err = io.ReadAll(part)
				if err != nil {
					t.Fatalf("failed to read job_info part: %v", err)
				}
			}
		}

		// Verify all 3 parts are present.
		for _, expected := range []string{"config", "data_file", "job_info"} {
			if !partNames[expected] {
				t.Errorf("missing expected multipart field %q", expected)
			}
		}

		// Verify job_info JSON has required fields.
		if len(jobInfoData) > 0 {
			var jobInfo map[string]interface{}
			if err := json.Unmarshal(jobInfoData, &jobInfo); err != nil {
				t.Fatalf("failed to parse job_info JSON: %v", err)
			}
			if _, ok := jobInfo["id"]; !ok {
				t.Error("job_info missing 'id' field")
			}
			if _, ok := jobInfo["created_at"]; !ok {
				t.Error("job_info missing 'created_at' field")
			}
			if _, ok := jobInfo["data_name"]; !ok {
				t.Error("job_info missing 'data_name' field")
			}
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"id": "ignored-server-id"})
	}))
	defer server.Close()

	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL},
		&NoAuth{},
	)
	client.ApplianceMode = true

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	jobID, err := client.SubmitJob(context.Background(), config, strings.NewReader("fake-audio-data"), "test.wav")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the returned job ID is 24 chars and alphanumeric.
	if len(jobID) != 24 {
		t.Errorf("expected job ID length 24, got %d", len(jobID))
	}
	matched, _ := regexp.MatchString(`^[a-z0-9]{24}$`, jobID)
	if !matched {
		t.Errorf("expected job ID to be lowercase alphanumeric, got %q", jobID)
	}
}

func TestGenerateJobID(t *testing.T) {
	idPattern := regexp.MustCompile(`^[a-z0-9]{24}$`)

	id1, err := generateJobID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(id1) != 24 {
		t.Errorf("expected length 24, got %d", len(id1))
	}
	if !idPattern.MatchString(id1) {
		t.Errorf("expected lowercase alphanumeric, got %q", id1)
	}

	id2, err := generateJobID()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(id2) != 24 {
		t.Errorf("expected length 24, got %d", len(id2))
	}
	if !idPattern.MatchString(id2) {
		t.Errorf("expected lowercase alphanumeric, got %q", id2)
	}

	// Two calls should produce different values.
	if id1 == id2 {
		t.Errorf("expected different IDs, both were %q", id1)
	}
}

func TestBatchClient_GetFeatures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/discovery/features" {
			t.Errorf("expected /v1/discovery/features, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("expected Bearer test-token auth header")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"batch": {
				"en": {
					"diarization": ["speaker", "channel"],
					"features": ["sentiment_analysis", "summarization", "auto_chapters", "topic_detection"],
					"translation_pairs": ["es", "fr", "de"]
				}
			},
			"realtime": {
				"en": {
					"diarization": ["speaker"],
					"features": ["translation"],
					"translation_pairs": ["es"]
				}
			}
		}`))
	}))
	defer server.Close()

	// Use server.URL + "/v2" as base to test the /v2 stripping logic
	client := NewBatchClient(
		ConnectionSettings{BatchURL: server.URL + "/v2"},
		&mockAuth{token: "test-token"},
	)

	features, err := client.GetFeatures(context.Background())
	if err != nil {
		t.Fatalf("GetFeatures failed: %v", err)
	}

	if len(features.Batch) != 1 {
		t.Fatalf("expected 1 batch language, got %d", len(features.Batch))
	}

	en := features.Batch["en"]
	if len(en.Diarization) != 2 {
		t.Errorf("expected 2 diarization modes, got %d", len(en.Diarization))
	}
	if len(en.Features) != 4 {
		t.Errorf("expected 4 features, got %d", len(en.Features))
	}
	if len(en.TranslationPairs) != 3 {
		t.Errorf("expected 3 translation pairs, got %d", len(en.TranslationPairs))
	}

	if len(features.Realtime) != 1 {
		t.Fatalf("expected 1 realtime language, got %d", len(features.Realtime))
	}
}
