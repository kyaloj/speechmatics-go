package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

// Mock client and models for demonstration
// In a real implementation, these would be imported from the speechmatics-go package

type BatchTranscriptionConfig struct {
	Language                 string   `json:"language"`
	DiarizationEnabled       bool     `json:"diarization_enabled,omitempty"`
	PunctuationOverhaul      bool     `json:"punctuation_overhaul,omitempty"`
	AdditionalVocab          []string `json:"additional_vocab,omitempty"`
	SentimentAnalysisEnabled bool     `json:"sentiment_analysis_enabled,omitempty"`
	SentimentSensitivity     string   `json:"sentiment_sensitivity,omitempty"`
}

type Client struct{}

func NewClient(apiKey string) *Client {
	return &Client{}
}

func (c *Client) SubmitBatchTranscription(ctx context.Context, audioFilePath string, config BatchTranscriptionConfig) (string, error) {
	// Mock implementation - in real code this would make API call
	return "job-12345", nil
}

func (c *Client) GetJobStatus(ctx context.Context, jobID string) (string, error) {
	// Mock implementation - in real code this would check API
	return "completed", nil
}

func (c *Client) GetTranscriptionResults(ctx context.Context, jobID string) (map[string]interface{}, error) {
	// Mock implementation - in real code this would fetch results
	return map[string]interface{}{
		"job_id":  jobID,
		"status":  "completed",
		"results": "Mock transcription results with sentiment analysis",
	}, nil
}

func main() {
	// Get API key from environment
	apiKey := os.Getenv("SPEECHMATICS_API_KEY")
	if apiKey == "" {
		log.Println("Note: SPEECHMATICS_API_KEY environment variable not set")
		log.Println("This is a demonstration - in real usage you would need a valid API key")
	}

	// Create client
	c := NewClient(apiKey)

	// Configure transcription
	config := BatchTranscriptionConfig{
		Language:            "en",
		DiarizationEnabled:  true,
		PunctuationOverhaul: true,
		AdditionalVocab:     []string{"Speechmatics", "transcription"},
		// Enable sentiment analysis for emotion detection in the audio
		SentimentAnalysisEnabled: true,
		SentimentSensitivity:     "medium", // Options: "low", "medium", "high"
	}

	fmt.Println("Configuration includes:")
	fmt.Printf("- Sentiment analysis: %v\n", config.SentimentAnalysisEnabled)
	fmt.Printf("- Sentiment sensitivity: %s\n", config.SentimentSensitivity)
	fmt.Printf("- Language: %s\n", config.Language)
	fmt.Printf("- Diarization: %v\n", config.DiarizationEnabled)
	fmt.Printf("- Punctuation overhaul: %v\n", config.PunctuationOverhaul)
	fmt.Printf("- Additional vocabulary: %v\n", config.AdditionalVocab)

	// Example file path - replace with your audio file
	audioFilePath := "path/to/your/audio.wav"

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

		if status == "completed" {
			// Get results
			results, err := c.GetTranscriptionResults(context.Background(), jobID)
			if err != nil {
				log.Fatalf("Failed to get results: %v", err)
			}

			fmt.Printf("Transcription completed. Results: %+v\n", results)
			break
		} else if status == "failed" {
			log.Fatal("Transcription job failed")
		}

		// Wait before polling again
		time.Sleep(30 * time.Second)
	}
}
