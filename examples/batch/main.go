// Batch transcription example for the Speechmatics Go client.
//
// Usage:
//
//	export SPEECHMATICS_API_KEY="your-api-key"
//	go run examples/batch/main.go --audio-file=/path/to/audio.wav
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	var audioFilePath string
	var language string

	flag.StringVar(&audioFilePath, "audio-file", "", "Path to the audio file to transcribe")
	flag.StringVar(&language, "language", "en", "Language code for transcription")
	flag.Parse()

	if audioFilePath == "" {
		log.Fatal("Error: --audio-file flag is required")
	}

	// Create connection settings (reads SPEECHMATICS_API_KEY from env)
	settings := client.ConnectionSettings{}
	settings.Resolve()

	// Create auth provider (uses API key directly as Bearer token)
	auth := &client.APIKeyAuth{APIKey: settings.APIKey}

	// Create batch client
	bc := client.NewBatchClient(settings, auth)

	// Configure the job with full feature set
	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language:       language,
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
			EnableEntities: true,
			AdditionalVocab: []models.AdditionalVocabItem{
				{Content: "Speechmatics", SoundsLike: []string{"speech matics"}},
			},
		},
		SentimentAnalysisConfig: &models.SentimentAnalysisConfig{},
		SummarizationConfig: &models.SummarizationConfig{
			ContentType:   "auto",
			SummaryLength: "brief",
			SummaryType:   "bullets",
		},
		TopicDetectionConfig: &models.TopicDetectionConfig{},
		AutoChaptersConfig:   &models.AutoChaptersConfig{},
		TranslationConfig: &models.TranslationConfig{
			TargetLanguages: []string{"es", "de"},
		},
	}

	// Open audio file
	audioFile, err := os.Open(audioFilePath)
	if err != nil {
		log.Fatalf("Failed to open audio file: %v", err)
	}
	defer audioFile.Close()

	// Submit job
	ctx := context.Background()
	fmt.Println("Submitting batch transcription job...")
	jobID, err := bc.SubmitJob(ctx, config, audioFile, audioFilePath)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted: %s\n", jobID)

	// Poll for completion
	for {
		status, err := bc.GetJobStatus(ctx, jobID)
		if err != nil {
			log.Fatalf("Failed to get job status: %v", err)
		}
		fmt.Printf("Status: %s\n", status.Status)

		if status.Status == "done" {
			break
		}
		if status.Status == "rejected" {
			log.Fatal("Job was rejected")
		}
		time.Sleep(5 * time.Second)
	}

	// Get results
	result, err := bc.GetTranscriptionResult(ctx, jobID)
	if err != nil {
		log.Fatalf("Failed to get results: %v", err)
	}

	// Print results as JSON
	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal results: %v", err)
	}
	fmt.Printf("\nTranscription Results:\n%s\n", string(resultJSON))

	// Print summary if available
	if result.Summary != nil {
		fmt.Printf("\nSummary: %s\n", result.Summary.Content)
	}

	// Print sentiment if available
	if result.SentimentAnalysis != nil {
		fmt.Printf("\nSentiment: %d positive, %d neutral, %d negative\n",
			result.SentimentAnalysis.Summary.Overall.PositiveCount,
			result.SentimentAnalysis.Summary.Overall.NeutralCount,
			result.SentimentAnalysis.Summary.Overall.NegativeCount,
		)
	}

	// Print chapters if available
	if len(result.Chapters) > 0 {
		fmt.Println("\nChapters:")
		for _, ch := range result.Chapters {
			fmt.Printf("  [%.1fs-%.1fs] %s\n", ch.StartTime, ch.EndTime, ch.Title)
		}
	}

	// Print translations if available
	for lang, segments := range result.Translations {
		fmt.Printf("\nTranslation (%s):\n", lang)
		for _, seg := range segments {
			fmt.Printf("  %s\n", seg.Content)
		}
	}
}
