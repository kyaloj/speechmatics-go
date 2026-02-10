package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jsgoecke/speechmatics-go/models"
)

const defaultBatchURL = "https://asr.api.speechmatics.com/v2"

// BatchClient handles batch transcription requests to the Speechmatics HTTP API.
// It submits audio files for asynchronous transcription and provides methods to
// manage and retrieve job results.
type BatchClient struct {
	baseURL       string
	auth          AuthProvider
	httpClient    *http.Client
	ApplianceMode bool
}

// NewBatchClient creates a new BatchClient for submitting and managing batch
// transcription jobs. The settings.BatchURL is used as the base URL. If empty,
// it falls back to the SPEECHMATICS_BATCH_URL environment variable, then to the
// default "https://asr.api.speechmatics.com/v2".
func NewBatchClient(settings ConnectionSettings, auth AuthProvider) *BatchClient {
	baseURL := settings.BatchURL
	if baseURL == "" {
		baseURL = os.Getenv("SPEECHMATICS_BATCH_URL")
	}
	if baseURL == "" {
		baseURL = defaultBatchURL
	}

	return &BatchClient{
		baseURL:    baseURL,
		auth:       auth,
		httpClient: &http.Client{},
	}
}

// doRequest is a helper that creates an authenticated HTTP request, executes it,
// and returns the response. It obtains a token from the AuthProvider and sets the
// Authorization header. On non-2xx responses, it reads the body and returns an
// *APIError. The caller is responsible for closing the response body on success.
func (c *BatchClient) doRequest(ctx context.Context, method, url string, body io.Reader, contentType string) (*http.Response, error) {
	token, err := c.auth.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(respBody),
		}
	}

	return resp, nil
}

// generateJobID generates a 24-character alphanumeric string for use as a
// client-generated job ID when operating in appliance mode.
func generateJobID() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, 24)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("failed to generate random job ID: %w", err)
		}
		result[i] = charset[n.Int64()]
	}
	return string(result), nil
}

// SubmitJob submits a batch transcription job with an audio file. It creates a
// multipart form request containing the job configuration as JSON and the audio
// data as a binary file part. Returns the job ID on success.
func (c *BatchClient) SubmitJob(ctx context.Context, config models.BatchJobConfig, audioReader io.Reader, filename string) (string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Write the config part as JSON.
	configJSON, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}

	configPart, err := writer.CreateFormField("config")
	if err != nil {
		return "", fmt.Errorf("failed to create config form field: %w", err)
	}
	if _, err := configPart.Write(configJSON); err != nil {
		return "", fmt.Errorf("failed to write config: %w", err)
	}

	// Write the audio data part.
	dataPart, err := writer.CreateFormFile("data_file", filename)
	if err != nil {
		return "", fmt.Errorf("failed to create data_file form field: %w", err)
	}
	if _, err := io.Copy(dataPart, audioReader); err != nil {
		return "", fmt.Errorf("failed to write audio data: %w", err)
	}

	// In appliance mode, generate a client-side job ID and add job_info part.
	var applianceJobID string
	if c.ApplianceMode {
		applianceJobID, err = generateJobID()
		if err != nil {
			return "", err
		}

		jobInfo := map[string]interface{}{
			"id":         applianceJobID,
			"created_at": time.Now().UTC().Format(time.RFC3339),
			"data_name":  filename,
			"duration":   30,
		}
		jobInfoJSON, err := json.Marshal(jobInfo)
		if err != nil {
			return "", fmt.Errorf("failed to marshal job_info: %w", err)
		}

		jobInfoPart, err := writer.CreateFormField("job_info")
		if err != nil {
			return "", fmt.Errorf("failed to create job_info form field: %w", err)
		}
		if _, err := jobInfoPart.Write(jobInfoJSON); err != nil {
			return "", fmt.Errorf("failed to write job_info: %w", err)
		}
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close multipart writer: %w", err)
	}

	resp, err := c.doRequest(ctx, http.MethodPost, c.baseURL+"/jobs", &buf, writer.FormDataContentType())
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	// In appliance mode, return the client-generated job ID.
	if c.ApplianceMode {
		return applianceJobID, nil
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.ID, nil
}

// SubmitJobFromURL submits a batch transcription job where the audio is fetched
// from a remote URL specified in the config's FetchData field. Unlike SubmitJob,
// no audio file is uploaded directly. Returns the job ID on success.
func (c *BatchClient) SubmitJobFromURL(ctx context.Context, config models.BatchJobConfig) (string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Write the config part as JSON.
	configJSON, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}

	configPart, err := writer.CreateFormField("config")
	if err != nil {
		return "", fmt.Errorf("failed to create config form field: %w", err)
	}
	if _, err := configPart.Write(configJSON); err != nil {
		return "", fmt.Errorf("failed to write config: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close multipart writer: %w", err)
	}

	resp, err := c.doRequest(ctx, http.MethodPost, c.baseURL+"/jobs", &buf, writer.FormDataContentType())
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.ID, nil
}

// GetJobStatus retrieves the current status of a batch transcription job.
// The response includes job metadata such as creation time, status, and duration.
func (c *BatchClient) GetJobStatus(ctx context.Context, jobID string) (*models.JobInfo, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, c.baseURL+"/jobs/"+jobID, nil, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		Job models.JobInfo `json:"job"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode job status: %w", err)
	}

	return &result.Job, nil
}

// GetTranscriptionResult retrieves the JSON transcript for a completed batch job.
// The response includes the full transcript with all enabled enrichments such as
// sentiment analysis, topics, chapters, and translations.
func (c *BatchClient) GetTranscriptionResult(ctx context.Context, jobID string) (*models.TranscriptResult, error) {
	url := fmt.Sprintf("%s/jobs/%s/transcript?format=json-v2", c.baseURL, jobID)

	resp, err := c.doRequest(ctx, http.MethodGet, url, nil, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var result models.TranscriptResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode transcript result: %w", err)
	}

	return &result, nil
}

// ListJobs retrieves a list of batch transcription jobs. The limit parameter
// controls the maximum number of jobs to return (0 means no limit parameter is
// sent, using the API default). The createdBefore parameter filters to jobs
// created before the specified ISO 8601 timestamp (empty string omits the filter).
func (c *BatchClient) ListJobs(ctx context.Context, limit int, createdBefore string) ([]models.JobInfo, error) {
	url := c.baseURL + "/jobs"

	// Build query params only if non-zero/non-empty.
	sep := "?"
	if limit > 0 {
		url += fmt.Sprintf("%slimit=%d", sep, limit)
		sep = "&"
	}
	if createdBefore != "" {
		url += fmt.Sprintf("%screated_before=%s", sep, createdBefore)
	}

	resp, err := c.doRequest(ctx, http.MethodGet, url, nil, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		Jobs []models.JobInfo `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode jobs list: %w", err)
	}

	return result.Jobs, nil
}

// DeleteJob deletes a batch transcription job. If force is true, the job will be
// cancelled even if it is currently running.
func (c *BatchClient) DeleteJob(ctx context.Context, jobID string, force bool) error {
	url := c.baseURL + "/jobs/" + jobID
	if force {
		url += "?force=true"
	}

	resp, err := c.doRequest(ctx, http.MethodDelete, url, nil, "")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	return nil
}

// GetTranscriptionText retrieves the transcript for a completed batch job in
// plain text format.
func (c *BatchClient) GetTranscriptionText(ctx context.Context, jobID string) (string, error) {
	url := fmt.Sprintf("%s/jobs/%s/transcript?format=txt", c.baseURL, jobID)

	resp, err := c.doRequest(ctx, http.MethodGet, url, nil, "")
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read transcript text: %w", err)
	}

	return string(body), nil
}

// GetTranscriptionSRT retrieves the transcript for a completed batch job in
// SRT subtitle format.
func (c *BatchClient) GetTranscriptionSRT(ctx context.Context, jobID string) (string, error) {
	url := fmt.Sprintf("%s/jobs/%s/transcript?format=srt", c.baseURL, jobID)

	resp, err := c.doRequest(ctx, http.MethodGet, url, nil, "")
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read transcript SRT: %w", err)
	}

	return string(body), nil
}

// GetFeatures retrieves available features from the Speechmatics feature discovery endpoint.
// This calls GET /v1/discovery/features and returns supported languages, features, and translation pairs.
func (c *BatchClient) GetFeatures(ctx context.Context) (*models.DiscoveryFeatures, error) {
	// Note: discovery endpoint uses /v1, not /v2
	// We need to adjust the URL to use the base without /v2
	baseURL := c.baseURL
	baseURL = strings.TrimSuffix(baseURL, "/v2")

	resp, err := c.doRequest(ctx, "GET", baseURL+"/v1/discovery/features", nil, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var features models.DiscoveryFeatures
	if err := json.NewDecoder(resp.Body).Decode(&features); err != nil {
		return nil, fmt.Errorf("failed to decode discovery features: %w", err)
	}

	return &features, nil
}
