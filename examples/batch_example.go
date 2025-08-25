package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	// Example configuration for batch transcription with OAuth-style authentication
	// The API key is exchanged for a Bearer token which is used for subsequent requests
	connectionSettings := models.ConnectionSettings{
		BaseURL: "https://asr.api.speechmatics.com/v2",
		APIKey:  os.Getenv("SPEECHMATICS_API_KEY"), // Get API key from environment variable or set directly
		// Optional: customize auth endpoint if different from default (BaseURL + "/auth/token")
		// AuthURL: "https://custom.auth.endpoint/token",
		// Optional: customize how early to refresh token before expiration (default: 5 minutes)
		TokenRefreshThreshold: 5 * time.Minute,
	}

	fmt.Println("=== Batch Transcription Example ===")

	// Create client - automatically handles authentication and token management
	speechmaticsClient := client.NewClient(connectionSettings)

	// Configure transcription
	config := models.BatchTranscriptionConfig{
		Language:            "en",
		DiarizationEnabled:  true,
		PunctuationOverhaul: true,
		AdditionalVocab:     []string{"Speechmatics", "transcription"},
	}

	// Create context for API calls
	ctx := context.Background()

	// Submit a job (this would normally use a real audio file)
	// Authentication is handled automatically by the client
	fmt.Println("Submitting batch transcription job...")
	batchJob, err := speechmaticsClient.StartBatchTranscription(ctx, "path/to/audio.wav", config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted with ID: %s\n", batchJob.ID)

	// Check job status (this would normally use a real job ID)
	// Token refreshing is handled automatically behind the scenes
	fmt.Println("Checking job status...")
	jobStatus, err := speechmaticsClient.GetBatchTranscriptionStatus(ctx, batchJob.ID)
	if err != nil {
		log.Fatalf("Failed to get job status: %v", err)
	}
	fmt.Printf("Job status: %s\n", jobStatus.Status)

	// Wait for completion and get results
	fmt.Println("Waiting for transcription to complete...")
	// In a real implementation, you would poll until the job is complete

	// When job is complete, fetch the results
	// The client will automatically refresh the token if needed
	fmt.Println("Fetching transcription results...")
	results, err := speechmaticsClient.GetBatchTranscriptionResult(ctx, batchJob.ID)
	if err != nil {
		log.Fatalf("Failed to get results: %v", err)
	}
	fmt.Printf("Transcription: %s\n", results.Text)
}
