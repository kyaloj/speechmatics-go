package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jsgoecke/speechmatics-go/models"
)

// Speechmatics API client

// Client provides the functionality to interact with the Speechmatics API
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		baseURL: "https://asr.api.speechmatics.com/v2",
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 300 * time.Second, // 5 minutes timeout for long jobs
		},
	}
}

// logRequest logs the JSON request being sent to the API
func (c *Client) logRequest(method, url string, body interface{}) {
	if body != nil {
		jsonData, err := json.MarshalIndent(body, "", "  ")
		if err != nil {
			log.Printf("📤 REQUEST: %s %s\nBody: <error marshalling JSON: %v>", method, url, err)
		} else {
			log.Printf("📤 REQUEST: %s %s\n%s", method, url, string(jsonData))
		}
	} else {
		log.Printf("📤 REQUEST: %s %s", method, url)
	}
}

// logResponse logs the JSON response received from the API
func (c *Client) logResponse(statusCode int, body []byte) {
	log.Printf("📥 RESPONSE: HTTP %d", statusCode)
	if len(body) > 0 {
		// Try to pretty print JSON
		var jsonData interface{}
		if err := json.Unmarshal(body, &jsonData); err == nil {
			prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
			if err == nil {
				log.Printf("%s", string(prettyJSON))
			} else {
				log.Printf("%s", string(body))
			}
		} else {
			log.Printf("%s", string(body))
		}
	}
	log.Println("---")
}

func (c *Client) makeRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	url := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	// Log the request
	c.logRequest(method, url, body)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Log the response
	c.logResponse(resp.StatusCode, respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// SubmitBatchTranscription submits a batch transcription job to the Speechmatics API
func (c *Client) SubmitBatchTranscription(ctx context.Context, audioFilePath string, config models.BatchTranscriptionConfig) (string, error) {
	// Open the audio file
	audioFile, err := os.Open(audioFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to open audio file: %w", err)
	}
	defer audioFile.Close()

	// Create a pipe for multipart form data
	pipeReader, pipeWriter := io.Pipe()
	writer := multipart.NewWriter(pipeWriter)

	// Write multipart form data in a goroutine
	go func() {
		defer pipeWriter.Close()
		defer writer.Close()

		// Add config as JSON
		configJSON, err := json.Marshal(config)
		if err != nil {
			log.Printf("Failed to marshal config: %v", err)
			return
		}

		err = writer.WriteField("config", string(configJSON))
		if err != nil {
			log.Printf("Failed to write config field: %v", err)
			return
		}

		// Add audio file
		fileWriter, err := writer.CreateFormFile("data_file", filepath.Base(audioFilePath))
		if err != nil {
			log.Printf("Failed to create form file: %v", err)
			return
		}

		_, err = io.Copy(fileWriter, audioFile)
		if err != nil {
			log.Printf("Failed to copy audio file: %v", err)
			return
		}
	}()

	// Create request
	url := c.baseURL + "/jobs"
	req, err := http.NewRequestWithContext(ctx, "POST", url, pipeReader)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Log the request
	c.logRequest("POST", url, map[string]interface{}{
		"config":     config,
		"audio_file": audioFilePath,
	})

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Log the response
	c.logResponse(resp.StatusCode, respBody)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse response to get job ID
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return response.ID, nil
}

// GetJobStatus retrieves the status of a batch transcription job
func (c *Client) GetJobStatus(ctx context.Context, jobID string) (string, error) {
	respBody, err := c.makeRequest(ctx, "GET", "/jobs/"+jobID, nil)
	if err != nil {
		return "", err
	}

	// API returns a structure with a nested "job" object
	var response struct {
		Job models.JobInfo `json:"job"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Job.Status, nil
}

// GetTranscriptionResults retrieves the transcription results for a completed job
func (c *Client) GetTranscriptionResults(ctx context.Context, jobID string) (*models.TranscriptResult, error) {
	respBody, err := c.makeRequest(ctx, "GET", "/jobs/"+jobID+"/transcript", nil)
	if err != nil {
		return nil, err
	}

	var result models.TranscriptResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}

func main() {
	// Parse command line flags
	var audioFilePath string
	var language string
	var diarize bool
	var sentiment bool
	var entities bool
	var topics bool

	flag.StringVar(&audioFilePath, "audio-file", "", "Path to the audio file to transcribe")
	flag.StringVar(&language, "language", "en", "Language code for transcription")
	flag.BoolVar(&diarize, "diarize", false, "Enable speaker diarization")
	flag.BoolVar(&sentiment, "sentiment", false, "Enable sentiment analysis")
	flag.BoolVar(&entities, "entities", false, "Enable entity recognition")
	flag.BoolVar(&topics, "topics", false, "Enable topic detection")
	flag.Parse()

	// Check if audio file path is provided
	if audioFilePath == "" {
		log.Fatal("Error: --audio-file flag is required. Usage: go run examples/batch_example.go --audio-file=/path/to/audio.wav")
	}

	// Get API key from environment
	apiKey := os.Getenv("SPEECHMATICS_API_KEY")
	if apiKey == "" {
		log.Println("Note: SPEECHMATICS_API_KEY environment variable not set")
		log.Println("This is a demonstration - in real usage you would need a valid API key")
	}

	// Create client
	c := NewClient(apiKey)

	// Create additional vocabulary items
	additionalVocab := []models.AdditionalVocabItem{
		{Content: "Speechmatics"},
		{Content: "transcription"},
	}

	// Configure transcription based on flags
	config := models.BatchTranscriptionConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language:        language,
			AdditionalVocab: additionalVocab,
		},
	}

	// Set diarization if enabled
	if diarize {
		config.TranscriptionConfig.Diarization = "speaker"
	}

	// Enable sentiment analysis if requested
	if sentiment {
		config.SentimentAnalysisConfig = &models.SentimentAnalysisConfig{}
	}

	// Enable entities if requested
	if entities {
		config.TranscriptionConfig.EnableEntities = true
	}

	// Topics flag is no longer supported in the current API
	// The API error indicates topics_model is not an allowed property

	fmt.Println("Configuration includes:")
	fmt.Printf("- Sentiment analysis: %v\n", sentiment)
	fmt.Printf("- Language: %s\n", config.TranscriptionConfig.Language)
	fmt.Printf("- Diarization: %s\n", config.TranscriptionConfig.Diarization)
	fmt.Printf("- Additional vocabulary: %v\n", config.TranscriptionConfig.AdditionalVocab)
	fmt.Printf("- Entity recognition: %v\n", config.TranscriptionConfig.EnableEntities)
	fmt.Printf("- Topic detection: %v (not supported in current API)\n", topics)

	fmt.Printf("\nExample usage:\n")
	fmt.Printf("Audio file: %s\n", audioFilePath)

	// Submit batch transcription job
	jobID, err := c.SubmitBatchTranscription(context.Background(), audioFilePath, config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}

	fmt.Printf("Submitted batch transcription job: %s\n", jobID)

	// Poll for completion (simplified example)
	// In a real application, you might want to implement proper polling with retries
	for {
		status, err := c.GetJobStatus(context.Background(), jobID)
		if err != nil {
			log.Fatalf("Failed to get job status: %v", err)
		}

		fmt.Printf("Job status: %s\n", status)

		if status == "done" {
			// Get results
			results, err := c.GetTranscriptionResults(context.Background(), jobID)
			if err != nil {
				log.Fatalf("Failed to get results: %v", err)
			}

			// Marshal the results to pretty-printed JSON for better readability
			resultJSON, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				log.Printf("Error marshaling results to JSON: %v", err)
			} else {
				fmt.Printf("Transcription completed. Results:\n%s\n", string(resultJSON))
			}
			break
		} else if status == "failed" {
			log.Fatal("Transcription job failed")
		}

		// Wait before polling again
		time.Sleep(30 * time.Second)
	}
}
