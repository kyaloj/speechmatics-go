# Quickstart Guide

This guide covers installation and common usage patterns for the Speechmatics Go client library.

## Installation

```bash
go get github.com/jsgoecke/speechmatics-go
```

Requires Go 1.24 or later. The only external dependency is `github.com/gorilla/websocket` for real-time transcription.

## Environment Variables

The client reads these environment variables automatically:

| Variable | Description | Default |
|---|---|---|
| `SPEECHMATICS_API_KEY` | API key for authentication (used when not set explicitly) | none |
| `SPEECHMATICS_BATCH_URL` | Base URL for the batch transcription API | `https://asr.api.speechmatics.com/v2` |
| `SPEECHMATICS_RT_URL` | Base URL for the real-time transcription API | `wss://eu.rt.speechmatics.com/v2` |

## Batch Transcription (Basic)

Submit an audio file, poll for completion, and retrieve the transcript.

```go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	// Create connection settings. If APIKey is empty, the client reads
	// SPEECHMATICS_API_KEY from the environment automatically.
	settings := models.ConnectionSettings{
		BatchURL: "https://asr.api.speechmatics.com/v2",
		APIKey:   os.Getenv("SPEECHMATICS_API_KEY"),
	}

	// Create the batch client.
	bc, err := client.NewBatchClient(settings)
	if err != nil {
		log.Fatalf("Failed to create batch client: %v", err)
	}

	// Configure the transcription job.
	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	// Submit the job with an audio file.
	jobID, err := bc.SubmitJob("recording.mp3", config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted: %s\n", jobID)

	// Poll until the job completes.
	for {
		status, err := bc.GetJobStatus(jobID)
		if err != nil {
			log.Fatalf("Failed to get job status: %v", err)
		}
		fmt.Printf("Status: %s\n", status)

		if status == "done" {
			break
		}
		if status == "rejected" || status == "deleted" {
			log.Fatalf("Job ended with status: %s", status)
		}
		time.Sleep(10 * time.Second)
	}

	// Retrieve the transcript results.
	result, err := bc.GetTranscriptionResults(jobID)
	if err != nil {
		log.Fatalf("Failed to get results: %v", err)
	}

	// Print each transcribed word.
	for _, item := range result.Results {
		for _, alt := range item.Alternatives {
			fmt.Printf("%s ", alt.Content)
		}
	}
	fmt.Println()
}
```

## Batch Transcription (Full Features)

Enable sentiment analysis, summarization, topic detection, translation, and auto chapters in a single job.

```go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	settings := models.ConnectionSettings{
		BatchURL: "https://asr.api.speechmatics.com/v2",
		APIKey:   os.Getenv("SPEECHMATICS_API_KEY"),
	}

	bc, err := client.NewBatchClient(settings)
	if err != nil {
		log.Fatalf("Failed to create batch client: %v", err)
	}

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language:       "en",
			Diarization:    "speaker",
			OperatingPoint: "enhanced",
			EnableEntities: true,
			AdditionalVocab: []models.AdditionalVocabItem{
				{Content: "Speechmatics"},
				{Content: "diarization"},
			},
		},

		// Sentiment analysis: an empty config pointer enables the feature.
		SentimentAnalysisConfig: &models.SentimentAnalysisConfig{},

		// Summarization with brief bullet points.
		SummarizationConfig: &models.SummarizationConfig{
			ContentType:   "informative",
			SummaryLength: "brief",
			SummaryType:   "bullets",
		},

		// Topic detection with optional custom topics.
		TopicDetectionConfig: &models.TopicDetectionConfig{},

		// Translation to Spanish and German.
		TranslationConfig: &models.TranslationConfig{
			TargetLanguages: []string{"es", "de"},
		},

		// Auto chapters.
		AutoChaptersConfig: &models.AutoChaptersConfig{},
	}

	jobID, err := bc.SubmitJob("meeting.wav", config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted: %s\n", jobID)

	// Poll until done.
	for {
		status, err := bc.GetJobStatus(jobID)
		if err != nil {
			log.Fatalf("Failed to get job status: %v", err)
		}
		if status == "done" {
			break
		}
		if status == "rejected" || status == "deleted" {
			log.Fatalf("Job ended with status: %s", status)
		}
		time.Sleep(10 * time.Second)
	}

	result, err := bc.GetTranscriptionResults(jobID)
	if err != nil {
		log.Fatalf("Failed to get results: %v", err)
	}

	// Sentiment analysis results.
	if result.SentimentAnalysis != nil {
		fmt.Printf("Sentiment segments: %d\n", len(result.SentimentAnalysis.Segments))
		for _, seg := range result.SentimentAnalysis.Segments {
			fmt.Printf("  [%.1f-%.1f] %s: %s\n",
				seg.StartTime, seg.EndTime, seg.Sentiment, seg.Text)
		}
	}

	// Summary.
	if result.Summary != nil {
		fmt.Printf("Summary: %s\n", result.Summary.Content)
	}

	// Chapters.
	if result.Chapters != nil {
		for _, ch := range result.Chapters.Chapters {
			fmt.Printf("Chapter [%.1f-%.1f]: %s\n",
				ch.StartTime, ch.EndTime, ch.Title)
		}
	}

	// Topics.
	if result.Topics != nil {
		for _, seg := range result.Topics.Segments {
			fmt.Printf("Topic [%.1f-%.1f]: %v\n",
				seg.StartTime, seg.EndTime, seg.Topics)
		}
	}

	// Translations.
	if result.Translations != nil {
		for lang, translation := range result.Translations {
			fmt.Printf("Translation (%s): %s\n", lang, translation)
		}
	}
}
```

## Real-Time Transcription

Stream audio over a WebSocket connection and receive transcript events via callbacks.

```go
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	settings := models.ConnectionSettings{
		RealtimeURL: "wss://eu.rt.speechmatics.com/v2",
		APIKey:      os.Getenv("SPEECHMATICS_API_KEY"),
	}

	rtc, err := client.NewRealTimeClient(settings)
	if err != nil {
		log.Fatalf("Failed to create real-time client: %v", err)
	}

	// Register event handlers for different message types.
	rtc.OnTranscript(func(msg client.TranscriptMessage) {
		for _, result := range msg.Results {
			for _, alt := range result.Alternatives {
				fmt.Printf("[final] %s", alt.Content)
			}
		}
		fmt.Println()
	})

	rtc.OnPartialTranscript(func(msg client.TranscriptMessage) {
		for _, result := range msg.Results {
			for _, alt := range result.Alternatives {
				fmt.Printf("[partial] %s", alt.Content)
			}
		}
		fmt.Println()
	})

	rtc.OnTranslation(func(msg client.TranslationMessage) {
		fmt.Printf("[translation %s] %s\n", msg.Language, msg.Content)
	})

	rtc.OnError(func(msg client.ErrorMessage) {
		log.Printf("Error from server: %s (code: %s)", msg.Reason, msg.Code)
	})

	rtc.OnInfo(func(msg client.InfoMessage) {
		fmt.Printf("Info: %s - %s\n", msg.Type, msg.Reason)
	})

	// Connect to the real-time API.
	if err := rtc.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer rtc.Disconnect()

	// Start recognition with audio format and transcription config.
	err = rtc.StartRecognition(client.StartRecognitionMessage{
		AudioFormat: client.AudioFormat{
			Type:       "raw",
			Encoding:   "pcm_s16le",
			SampleRate: 16000,
		},
		TranscriptionConfig: models.RTTranscriptionConfig{
			Language:       "en",
			EnablePartials: true,
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
			MaxDelay:       2.0,
		},
	})
	if err != nil {
		log.Fatalf("Failed to start recognition: %v", err)
	}

	// Open the audio file and send it in chunks as binary frames.
	f, err := os.Open("audio.raw")
	if err != nil {
		log.Fatalf("Failed to open audio file: %v", err)
	}
	defer f.Close()

	buf := make([]byte, 8192)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			if sendErr := rtc.SendAudio(buf[:n]); sendErr != nil {
				log.Fatalf("Failed to send audio: %v", sendErr)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Failed to read audio: %v", err)
		}
	}

	// Signal that all audio has been sent.
	if err := rtc.SendEndOfStream(); err != nil {
		log.Fatalf("Failed to send EndOfStream: %v", err)
	}

	// Wait for the server to finish processing and send EndOfTranscript.
	if err := rtc.WaitForEndOfTranscript(); err != nil {
		log.Fatalf("Error waiting for EndOfTranscript: %v", err)
	}

	fmt.Println("Transcription session complete.")
}
```

## JWT Authentication

Use temporary JWT tokens instead of passing the long-lived API key directly. The JWT is generated via the Speechmatics management platform and auto-refreshes before expiry.

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	// Create a JWTAuth that generates short-lived tokens from your API key.
	// The client calls POST https://mp.speechmatics.com/v1/api_keys with
	// the API key, TTL, and type to obtain a temporary JWT. Tokens are
	// cached and automatically refreshed before they expire.
	auth := client.JWTAuth{
		APIKey: os.Getenv("SPEECHMATICS_API_KEY"),
		TTL:    3600, // Token lifetime in seconds.
		Type:   "batch", // "batch" or "rt" depending on the client.
	}

	settings := models.ConnectionSettings{
		BatchURL: "https://asr.api.speechmatics.com/v2",
		Auth:     &auth,
	}

	bc, err := client.NewBatchClient(settings)
	if err != nil {
		log.Fatalf("Failed to create batch client: %v", err)
	}

	// All requests automatically use the temporary JWT.
	// If the JWT is near expiry, the client refreshes it transparently.
	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	jobID, err := bc.SubmitJob("recording.mp3", config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted with JWT auth: %s\n", jobID)
}
```

For real-time transcription with JWT, set `Type` to `"rt"`:

```go
auth := client.JWTAuth{
	APIKey: os.Getenv("SPEECHMATICS_API_KEY"),
	TTL:    3600,
	Type:   "rt",
}

settings := models.ConnectionSettings{
	RealtimeURL: "wss://eu.rt.speechmatics.com/v2",
	Auth:        &auth,
}

rtc, err := client.NewRealTimeClient(settings)
if err != nil {
	log.Fatalf("Failed to create real-time client: %v", err)
}
// ... use rtc as shown in the real-time example above.
```

## Environment Variables Only

You can configure the client entirely through environment variables without hardcoding any values:

```bash
export SPEECHMATICS_API_KEY="your-api-key-here"
export SPEECHMATICS_BATCH_URL="https://asr.api.speechmatics.com/v2"
export SPEECHMATICS_RT_URL="wss://eu.rt.speechmatics.com/v2"
```

```go
package main

import (
	"fmt"
	"log"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	// Empty ConnectionSettings: the client resolves API key from
	// SPEECHMATICS_API_KEY, batch URL from SPEECHMATICS_BATCH_URL
	// (default: https://asr.api.speechmatics.com/v2), and realtime URL
	// from SPEECHMATICS_RT_URL (default: wss://eu.rt.speechmatics.com/v2).
	settings := models.ConnectionSettings{}

	bc, err := client.NewBatchClient(settings)
	if err != nil {
		log.Fatalf("Failed to create batch client: %v", err)
	}

	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	jobID, err := bc.SubmitJob("recording.mp3", config)
	if err != nil {
		log.Fatalf("Failed to submit job: %v", err)
	}
	fmt.Printf("Job submitted: %s\n", jobID)
}
```
