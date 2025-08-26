// Package client provides HTTP clients for interacting with the Speechmatics API.
// It includes implementations for batch and real-time transcription services.
//
// The package contains two main client types:
//   - BatchClient: For processing pre-recorded audio files
//   - RealtimeClient: For processing audio streams in real-time
//
// Usage:
//
//	import (
//	    "speechmatics-go/client"
//	    "github.com/jsgoecke/speechmatics-go/models"
//	)
//
//	// Create a batch client
//	settings := models.ConnectionSettings{
//	    BaseURL: "https://asr.api.speechmatics.com/v2",
//	    APIKey:  "your-api-key",
//	}
//	batchClient := client.NewBatchClient(settings)
//
//	// Submit a transcription job
//	config := models.BatchTranscriptionConfig{
//	    Language: "en",
//	}
//	jobID, err := batchClient.SubmitJob("path/to/audio.mp3", config)
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jsgoecke/speechmatics-go/models"
)

// BatchClient handles batch transcription requests to the Speechmatics API.
// Batch transcription processes pre-recorded audio files and provides detailed results.
//
// Features:
//   - Submit audio files for asynchronous transcription
//   - Retrieve transcription results and job status
//   - Support for various audio formats (MP3, WAV, FLAC, etc.)
//   - Configurable transcription parameters
//
// Example usage:
//
//	settings := models.ConnectionSettings{
//	    BaseURL: "https://asr.api.speechmatics.com/v2",
//	    APIKey:  "your-api-key",
//	}
//	client := NewBatchClient(settings)
//
//	config := models.BatchTranscriptionConfig{
//	    Language: "en",
//	}
//	jobID, err := client.SubmitJob("audio.mp3", config)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Poll for results
//	for {
//	    status, err := client.GetJobStatus(jobID)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    if status["status"] == "completed" {
//	        break
//	    }
//	    time.Sleep(5 * time.Second)
//	}
type BatchClient struct {
	settings models.ConnectionSettings
	client   *http.Client
}

// NewBatchClient creates a new BatchClient with the provided connection settings.
func NewBatchClient(settings models.ConnectionSettings) *BatchClient {
	return &BatchClient{
		settings: settings,
		client:   &http.Client{},
	}
}

// SubmitJob submits an audio file for batch transcription and returns the job ID.
//
// This method uploads an audio file and initiates asynchronous transcription processing
// on the Speechmatics API. The transcription job runs in the background, and the returned
// job ID can be used to poll for completion status and retrieve results.
//
// Parameters:
//   - audioPath: Path to the audio file to transcribe (supports MP3, WAV, FLAC, etc.)
//   - config: BatchTranscriptionConfig containing transcription parameters (language, etc.)
//
// Returns:
//   - string: The unique job ID for tracking the transcription job
//   - error: An error if the submission fails, including network issues or API errors
//
// Example:
//
//	jobID, err := client.SubmitJob("audio.mp3", models.BatchTranscriptionConfig{
//	    Language: "en",
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Notes:
//   - The audio file is uploaded as multipart form data
//   - Configuration is sent as JSON in the "config" field
//   - HTTP 201 (Created) response indicates successful submission
//   - The job ID is extracted from the response JSON
func (bc *BatchClient) SubmitJob(audioPath string, config models.BatchTranscriptionConfig) (string, error) {
	// Prepare the multipart form data
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add configuration as JSON
	configData, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := writer.WriteField("config", string(configData)); err != nil {
		return "", fmt.Errorf("failed to write config field: %w", err)
	}

	// Add audio file
	file, err := writer.CreateFormFile("data_file", filepath.Base(audioPath))
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}

	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		return "", fmt.Errorf("failed to read audio file: %w", err)
	}

	if _, err := file.Write(audioData); err != nil {
		return "", fmt.Errorf("failed to write audio data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close writer: %w", err)
	}

	// Create the HTTP request
	url := bc.settings.BaseURL + "/jobs"
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+bc.settings.APIKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Execute the request
	resp, err := bc.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response to get job ID
	var response struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return response.ID, nil
}

// GetJobStatus retrieves the status of a batch transcription job.
//
// This method polls the Speechmatics API to check the current status of a transcription job
// that was previously submitted using SubmitJob. It extracts just the status string (e.g., "running", "done")
// from the job info to make it easier to check for completion.
//
// Parameters:
//   - jobID: The unique job identifier returned by SubmitJob
//
// Returns:
//   - string: The job status (e.g., "running", "done", "failed")
//   - error: An error if the request fails or the job ID is invalid
//
// Example:
//
//	status, err := client.GetJobStatus(jobID)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if status == "done" {
//	    // Get the transcription results
//	    results, err := client.GetTranscriptionResults(jobID)
//	}
//
// Notes:
//   - This method should be called periodically to poll for job completion
//   - The polling interval should be reasonable (e.g., 5-10 seconds) to avoid rate limiting
//   - Common status values: "running", "done", "failed"
func (bc *BatchClient) GetJobStatus(jobID string) (string, error) {
	url := fmt.Sprintf("%s/jobs/%s", bc.settings.BaseURL, jobID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+bc.settings.APIKey)

	resp, err := bc.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response which has a nested structure
	var response struct {
		Job struct {
			Status string `json:"status"`
		} `json:"job"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Job.Status, nil
}

// GetTranscriptionResults retrieves the transcription results for a completed job.
//
// This method fetches the full transcription results for a job that has been completed.
// It should be called after confirming the job status is "done" using GetJobStatus.
//
// Parameters:
//   - jobID: The unique job identifier returned by SubmitJob
//
// Returns:
//   - *models.TranscriptResult: A struct containing the full transcription results
//   - error: An error if the request fails or the job ID is invalid
//
// Example:
//
//	status, err := client.GetJobStatus(jobID)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if status["job"].(map[string]interface{})["status"] == "done" {
//	    results, err := client.GetTranscriptionResults(jobID)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Printf("Transcription completed with %d results\n", len(results.Results))
//	}
//
// Notes:
//   - This method should only be called after the job status is "done"
//   - The returned results include detailed information such as start/end times,
//     confidence scores, and any additional metadata requested in the job configuration
func (bc *BatchClient) GetTranscriptionResults(jobID string) (*models.TranscriptResult, error) {
	url := fmt.Sprintf("%s/jobs/%s/transcript", bc.settings.BaseURL, jobID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+bc.settings.APIKey)

	resp, err := bc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result models.TranscriptResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}
