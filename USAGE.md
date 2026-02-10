# Programmatic Usage Guide

This guide covers how to use the `speechmatics-go` library effectively in your Go programs.

## Installation

```bash
go get github.com/jsgoecke/speechmatics-go
```

Requires Go 1.24+.

## Package Structure

```
github.com/jsgoecke/speechmatics-go/client  # BatchClient, RealTimeClient, auth providers
github.com/jsgoecke/speechmatics-go/models  # Config types, response types, RT messages
```

---

## Authentication

Every client requires an `AuthProvider`. Choose the one that fits your use case.

### Direct API Key (simplest)

```go
auth := &client.APIKeyAuth{APIKey: "your-api-key"}
```

If `APIKey` is empty, it reads from the `SPEECHMATICS_API_KEY` environment variable automatically:

```go
// Reads SPEECHMATICS_API_KEY from env
auth := &client.APIKeyAuth{}
```

### JWT Authentication (production)

Exchanges a long-lived API key for a short-lived JWT via the Speechmatics management platform. Tokens are cached and auto-refreshed 30 seconds before expiry. Thread-safe.

```go
auth := &client.JWTAuth{
    APIKey: "your-long-lived-key", // or set SPEECHMATICS_API_KEY env var
    TTL:    3600,                  // token lifetime in seconds
    Type:   "batch",               // "batch" or "rt" (real-time)
}
```

### No Authentication (local appliance)

For on-premise Speechmatics appliances running in HTTP mode:

```go
auth := &client.NoAuth{}
```

## Connection Settings

`ConnectionSettings` configures API endpoints. Call `Resolve()` to fill empty fields from environment variables and defaults.

```go
settings := client.ConnectionSettings{
    BatchURL:    "https://asr.api.speechmatics.com/v2",  // or SPEECHMATICS_BATCH_URL env var
    RealtimeURL: "wss://eu2.rt.speechmatics.com/v2",     // or SPEECHMATICS_RT_URL env var
    APIKey:      "",                                       // or SPEECHMATICS_API_KEY env var
}
settings.Resolve() // fills empty fields from env vars / defaults
```

You only need to set fields you want to override. `Resolve()` handles the rest.

---

## Batch Transcription

Batch transcription submits audio files for asynchronous processing. The workflow is: submit, poll for completion, retrieve results.

### Basic Batch Transcription

```go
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
    ctx := context.Background()

    settings := client.ConnectionSettings{}
    settings.Resolve()

    auth := &client.APIKeyAuth{} // reads SPEECHMATICS_API_KEY from env
    bc := client.NewBatchClient(settings, auth)

    // Open audio file
    file, err := os.Open("recording.wav")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    // Configure job
    config := models.BatchJobConfig{
        Type: "transcription",
        TranscriptionConfig: models.TranscriptionConfig{
            Language: "en",
        },
    }

    // Submit
    jobID, err := bc.SubmitJob(ctx, config, file, "recording.wav")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Job submitted: %s\n", jobID)

    // Poll for completion
    for {
        status, err := bc.GetJobStatus(ctx, jobID)
        if err != nil {
            log.Fatal(err)
        }
        if status.Status == "done" {
            break
        }
        if status.Status == "rejected" {
            log.Fatalf("Job rejected")
        }
        time.Sleep(5 * time.Second)
    }

    // Get transcript (structured JSON)
    result, err := bc.GetTranscriptionResult(ctx, jobID)
    if err != nil {
        log.Fatal(err)
    }

    // Print words
    for _, item := range result.Results {
        for _, alt := range item.Alternatives {
            fmt.Print(alt.Content)
        }
    }
    fmt.Println()
}
```

### Submit from URL (no file upload)

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language: "en",
    },
    FetchData: &models.FetchData{
        URL: "https://example.com/audio.wav",
    },
}

jobID, err := bc.SubmitJobFromURL(ctx, config)
```

### Get Transcript in Different Formats

```go
// Structured JSON (for programmatic access)
result, err := bc.GetTranscriptionResult(ctx, jobID)

// Plain text
text, err := bc.GetTranscriptionText(ctx, jobID)

// SRT subtitles
srt, err := bc.GetTranscriptionSRT(ctx, jobID)
```

### List and Delete Jobs

```go
// List recent jobs (limit 10)
jobs, err := bc.ListJobs(ctx, 10, "")

// List jobs created before a timestamp
jobs, err := bc.ListJobs(ctx, 0, "2024-01-01T00:00:00Z")

for _, job := range jobs {
    fmt.Printf("Job %s: %s (%s)\n", job.ID, job.DataName, job.Status)
}

// Delete a job
err = bc.DeleteJob(ctx, jobID, false)

// Force-delete a running job
err = bc.DeleteJob(ctx, jobID, true)
```

### Feature Discovery

Query which features are available for each language:

```go
features, err := bc.GetFeatures(ctx)
if err != nil {
    log.Fatal(err)
}

// Check batch features for English
if lang, ok := features.Batch["en"]; ok {
    fmt.Printf("Diarization modes: %v\n", lang.Diarization)
    fmt.Printf("Features: %v\n", lang.Features)
    fmt.Printf("Translation pairs: %v\n", lang.TranslationPairs)
}
```

---

## Enabling Features (Batch)

Features are enabled by setting their config pointer to a non-nil value. An empty struct is valid -- its presence alone activates the feature.

### Speaker Diarization

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language:    "en",
        Diarization: "speaker",
    },
}
```

The speaker label appears on each `ResultItem.Speaker` in the response.

### Speaker Diarization with Tuning

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language:    "en",
        Diarization: "speaker",
        SpeakerDiarizationConfig: &models.SpeakerDiarizationConfig{
            SpeakerSensitivity: 0.7,  // 0.0-1.0, higher = more speakers
        },
    },
}
```

### Channel Diarization

For stereo/multi-channel audio (e.g. contact center with agent + caller on separate channels):

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language:    "en",
        Diarization: "channel",
        ChannelDiarizationLabels: []models.ChannelDiarizationLabel{
            {Channel: 0, Label: "Agent"},
            {Channel: 1, Label: "Caller"},
        },
    },
}
```

### Sentiment Analysis

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    SentimentAnalysisConfig: &models.SentimentAnalysisConfig{}, // empty struct activates it
}
```

Results in `result.SentimentAnalysis`:

```go
result, _ := bc.GetTranscriptionResult(ctx, jobID)

for _, seg := range result.SentimentAnalysis.Segments {
    fmt.Printf("[%s] %.1f-%.1f: %s (%.2f)\n",
        seg.Sentiment, seg.StartTime, seg.EndTime, seg.Text, seg.Confidence)
}

// Summary counts
fmt.Printf("Positive: %d, Neutral: %d, Negative: %d\n",
    result.SentimentAnalysis.Summary.Overall.PositiveCount,
    result.SentimentAnalysis.Summary.Overall.NeutralCount,
    result.SentimentAnalysis.Summary.Overall.NegativeCount)
```

### Summarization

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    SummarizationConfig: &models.SummarizationConfig{
        ContentType:   "informative",   // or "conversational"
        SummaryLength: "brief",         // or "detailed"
        SummaryType:   "paragraphs",    // or "bullets"
    },
}
```

Result:

```go
if result.Summary != nil {
    fmt.Println(result.Summary.Content)
}
```

### Auto Chapters

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    AutoChaptersConfig: &models.AutoChaptersConfig{}, // empty struct activates it
}
```

Result:

```go
for _, ch := range result.Chapters {
    fmt.Printf("%.1f-%.1f: %s\n  %s\n", ch.StartTime, ch.EndTime, ch.Title, ch.Summary)
}
```

### Topic Detection

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    TopicDetectionConfig: &models.TopicDetectionConfig{
        Topics: []string{"technology", "finance"}, // optional bias
    },
}
```

Result:

```go
if result.Topics != nil {
    // Per-segment topics
    for _, seg := range result.Topics.Segments {
        for _, t := range seg.Topics {
            fmt.Printf("%.1f-%.1f: %s\n", seg.StartTime, seg.EndTime, t.Topic)
        }
    }
    // Summary: topic -> count
    for topic, count := range result.Topics.Summary {
        fmt.Printf("%s: %d occurrences\n", topic, count)
    }
}
```

### Translation

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    TranslationConfig: &models.TranslationConfig{
        TargetLanguages: []string{"es", "fr", "de"},
    },
}
```

Result:

```go
for lang, segments := range result.Translations {
    fmt.Printf("--- %s ---\n", lang)
    for _, seg := range segments {
        fmt.Printf("%.1f-%.1f: %s\n", seg.StartTime, seg.EndTime, seg.Content)
    }
}
```

### Audio Event Detection

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    AudioEventsConfig: &models.AudioEventsConfig{
        Types: []string{"laughter", "music", "applause"},
    },
}
```

Result:

```go
for _, event := range result.AudioEvents {
    fmt.Printf("%s at %.1f-%.1f (confidence: %.2f)\n",
        event.Type, event.StartTime, event.EndTime, event.Confidence)
}
```

### Custom Vocabulary

Improve recognition of domain-specific terms:

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language: "en",
        AdditionalVocab: []models.AdditionalVocabItem{
            {Content: "Speechmatics", SoundsLike: []string{"speech matics"}},
            {Content: "gRPC"},
            {Content: "Kubernetes", SoundsLike: []string{"koo ber net eez"}},
        },
    },
}
```

### Enhanced Accuracy

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language:       "en",
        OperatingPoint: "enhanced", // default is "standard"
    },
}
```

### Combining Multiple Features

Features compose freely. Enable as many as needed:

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language:       "en",
        Diarization:    "speaker",
        OperatingPoint: "enhanced",
        EnableEntities: true,
        AdditionalVocab: []models.AdditionalVocabItem{
            {Content: "ACME Corp", SoundsLike: []string{"acme corp"}},
        },
    },
    SentimentAnalysisConfig: &models.SentimentAnalysisConfig{},
    SummarizationConfig: &models.SummarizationConfig{
        ContentType: "conversational",
        SummaryType: "bullets",
    },
    TopicDetectionConfig:  &models.TopicDetectionConfig{},
    AutoChaptersConfig:    &models.AutoChaptersConfig{},
    TranslationConfig:     &models.TranslationConfig{
        TargetLanguages: []string{"es"},
    },
}
```

---

## Real-Time Transcription

Real-time transcription streams audio over WebSocket and receives results via callbacks as audio is processed.

### Basic Real-Time Transcription

```go
package main

import (
    "context"
    "fmt"
    "io"
    "log"
    "os"

    "github.com/jsgoecke/speechmatics-go/client"
    "github.com/jsgoecke/speechmatics-go/models"
)

func main() {
    ctx := context.Background()

    settings := client.ConnectionSettings{}
    settings.Resolve()

    auth := &client.APIKeyAuth{}
    rtc := client.NewRealTimeClient(settings, auth)

    // Register callbacks BEFORE connecting
    rtc.OnTranscript(func(msg models.TranscriptMessage) {
        fmt.Printf("[Final] %s\n", msg.Transcript)
    })
    rtc.OnPartialTranscript(func(msg models.TranscriptMessage) {
        fmt.Printf("[Partial] %s\n", msg.Transcript)
    })
    rtc.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
        fmt.Println("Session complete.")
    })

    // Connect
    if err := rtc.Connect(ctx); err != nil {
        log.Fatal(err)
    }
    defer rtc.Close()

    // Start recognition
    audioFormat := models.AudioFormat{
        Type: "file", // auto-detect format from file header
    }
    transcriptionConfig := models.RTTranscriptionConfig{
        Language:       "en",
        EnablePartials: true,
    }
    if err := rtc.StartRecognition(ctx, audioFormat, transcriptionConfig); err != nil {
        log.Fatal(err)
    }

    // Stream audio in chunks
    file, err := os.Open("recording.wav")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    buf := make([]byte, 4096)
    for {
        n, err := file.Read(buf)
        if err == io.EOF {
            break
        }
        if err != nil {
            log.Fatal(err)
        }
        if err := rtc.SendAudio(buf[:n]); err != nil {
            log.Fatal(err)
        }
    }

    // Signal end of audio and wait for server to finish
    if err := rtc.SendEndOfStream(); err != nil {
        log.Fatal(err)
    }
    if err := rtc.WaitForEndOfTranscript(ctx); err != nil {
        log.Fatal(err)
    }
}
```

### Raw Audio Format

When sending raw PCM audio (no file header):

```go
audioFormat := models.AudioFormat{
    Type:       "raw",
    Encoding:   "pcm_s16le", // or "pcm_f32le", "mulaw"
    SampleRate: 16000,
}
```

### All Available Callbacks

Register any combination of these before calling `Connect()`:

```go
// Confirmation that recognition started
rtc.OnRecognitionStarted(func(msg models.RecognitionStartedMessage) {
    fmt.Printf("Session started: %s\n", msg.ID)
    fmt.Printf("Language: %s\n", msg.LanguagePackInfo.LanguageDescription)
})

// Server acknowledged an audio chunk
rtc.OnAudioAdded(func(msg models.AudioAddedMessage) {
    fmt.Printf("Audio chunk %d acknowledged\n", msg.SeqNo)
})

// Final transcript (immutable -- will not change)
rtc.OnTranscript(func(msg models.TranscriptMessage) {
    fmt.Printf("[Final] %s\n", msg.Transcript)
    // Access individual words:
    for _, item := range msg.Results {
        for _, alt := range item.Alternatives {
            fmt.Printf("  %s (%.2f confidence, speaker: %s)\n",
                alt.Content, alt.Confidence, alt.Speaker)
        }
    }
})

// Partial transcript (will be updated as more audio arrives)
rtc.OnPartialTranscript(func(msg models.TranscriptMessage) {
    fmt.Printf("[Partial] %s\n", msg.Transcript)
})

// Translation results
rtc.OnTranslation(func(msg models.TranslationMessage) {
    fmt.Printf("[Translation %s] ", msg.Language)
    for _, seg := range msg.Results {
        fmt.Print(seg.Content)
    }
    fmt.Println()
})

rtc.OnPartialTranslation(func(msg models.TranslationMessage) {
    fmt.Printf("[Partial Translation %s] ", msg.Language)
    for _, seg := range msg.Results {
        fmt.Print(seg.Content)
    }
    fmt.Println()
})

// End of utterance (natural pause detected)
rtc.OnEndOfUtterance(func(msg models.EndOfUtteranceMessage) {
    fmt.Printf("Utterance ended at %.2f\n", msg.Metadata.EndTime)
})

// Audio events (music, laughter, etc.)
rtc.OnAudioEventStarted(func(msg models.AudioEventMessage) {
    fmt.Printf("Audio event started: %s at %.2f\n", msg.Event.Type, msg.Event.StartTime)
})
rtc.OnAudioEventEnded(func(msg models.AudioEventMessage) {
    fmt.Printf("Audio event ended: %s at %.2f\n", msg.Event.Type, msg.Event.EndTime)
})

// Session info, warnings, errors
rtc.OnInfo(func(msg models.InfoMessage) {
    fmt.Printf("Info [%s]: %s\n", msg.Type, msg.Reason)
})
rtc.OnWarning(func(msg models.WarningMessage) {
    fmt.Printf("Warning [%s]: %s\n", msg.Type, msg.Reason)
})
rtc.OnError(func(msg models.ErrorMessage) {
    fmt.Printf("Error [%s]: %s\n", msg.Type, msg.Reason)
})

// Catch-all for unknown message types
rtc.OnUnknownMessage(func(msgType string, data []byte) {
    fmt.Printf("Unknown message type: %s\n", msgType)
})

// End of transcript (all audio processed)
rtc.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
    fmt.Println("All audio processed.")
})
```

### Real-Time with Speaker Diarization

```go
transcriptionConfig := models.RTTranscriptionConfig{
    Language:       "en",
    Diarization:    "speaker",
    EnablePartials: true,
    SpeakerDiarizationConfig: &models.SpeakerDiarizationConfig{
        SpeakerSensitivity: 0.5,
    },
}
```

### Real-Time with Translation

```go
transcriptionConfig := models.RTTranscriptionConfig{
    Language:       "en",
    EnablePartials: true,
    TranslationConfig: &models.TranslationConfig{
        TargetLanguages: []string{"es", "fr"},
        EnablePartials:  true,
    },
}
```

### Mid-Session Controls

Update configuration or force utterance boundaries during a live session:

```go
// Force the server to finalize the current utterance
if err := rtc.ForceEndOfUtterance(ctx); err != nil {
    log.Fatal(err)
}

// Update transcription config mid-session (e.g., change language)
newConfig := models.RTTranscriptionConfig{
    Language:       "fr",
    EnablePartials: true,
}
if err := rtc.SetRecognitionConfig(ctx, newConfig); err != nil {
    log.Fatal(err)
}
```

### Streaming from stdin

```go
buf := make([]byte, 4096)
for {
    n, err := os.Stdin.Read(buf)
    if err == io.EOF {
        break
    }
    if err != nil {
        log.Fatal(err)
    }
    if err := rtc.SendAudio(buf[:n]); err != nil {
        log.Fatal(err)
    }
}
```

### Context Cancellation

Use context deadlines to set session timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

// WaitForEndOfTranscript respects context cancellation
err := rtc.WaitForEndOfTranscript(ctx)
if err == context.DeadlineExceeded {
    fmt.Println("Session timed out")
}
```

---

## Local Appliance Mode

For on-premise Speechmatics batch appliances running as Docker containers in HTTP mode.

```go
settings := client.ConnectionSettings{
    BatchURL: "http://127.0.0.1:18000/v2",
}
settings.Resolve()

auth := &client.NoAuth{}
bc := client.NewBatchClient(settings, auth)
bc.ApplianceMode = true

// Submit job -- job ID is generated client-side (24-char alphanumeric)
file, _ := os.Open("recording.wav")
defer file.Close()

config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{
        Language: "en",
    },
}

jobID, err := bc.SubmitJob(ctx, config, file, "recording.wav")
// jobID is a client-generated string like "a1b2c3d4e5f6g7h8i9j0k1l2"
```

When `ApplianceMode` is true, `SubmitJob`:
- Generates a 24-character alphanumeric job ID using `crypto/rand`
- Adds a `job_info` multipart form field with the generated ID, timestamp, filename, and duration
- Returns the client-generated ID (does not parse the server response for an ID)

All other `BatchClient` methods (`GetJobStatus`, `GetTranscriptionResult`, etc.) work the same.

---

## Error Handling

### API Errors

HTTP errors are returned as `*client.APIError` with status code and message:

```go
import "errors"

result, err := bc.GetTranscriptionResult(ctx, jobID)
if err != nil {
    var apiErr *client.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("HTTP %d: %s\n", apiErr.StatusCode, apiErr.Message)

        switch apiErr.StatusCode {
        case 401:
            fmt.Println("Invalid or expired API key")
        case 404:
            fmt.Println("Job not found")
        case 429:
            fmt.Println("Rate limited -- back off and retry")
        }
    } else {
        fmt.Printf("Non-API error: %v\n", err)
    }
}
```

### WebSocket Errors

WebSocket close events are returned as `*client.WebSocketCloseError`:

```go
var wsErr *client.WebSocketCloseError
if errors.As(err, &wsErr) {
    fmt.Printf("WebSocket closed: code=%d type=%s reason=%s\n",
        wsErr.Code, wsErr.Type, wsErr.Reason)
}
```

### Auth Errors

Missing API keys return `*client.APIError` with a descriptive message:

```go
auth := &client.APIKeyAuth{} // no key set, SPEECHMATICS_API_KEY not in env
token, err := auth.GetToken(ctx)
// err: "no API key provided: set APIKey field or SPEECHMATICS_API_KEY environment variable"
```

---

## Patterns and Best Practices

### Polling Helper

Wrap the poll loop in a reusable function:

```go
func waitForJob(ctx context.Context, bc *client.BatchClient, jobID string, interval time.Duration) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }

        status, err := bc.GetJobStatus(ctx, jobID)
        if err != nil {
            return fmt.Errorf("status check failed: %w", err)
        }

        switch status.Status {
        case "done":
            return nil
        case "rejected":
            return fmt.Errorf("job rejected: %s", jobID)
        }

        time.Sleep(interval)
    }
}

// Usage:
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
defer cancel()

if err := waitForJob(ctx, bc, jobID, 5*time.Second); err != nil {
    log.Fatal(err)
}
```

### Processing Transcript Results

Build a full text string from structured results:

```go
func transcriptToText(result *models.TranscriptResult) string {
    var b strings.Builder
    for _, item := range result.Results {
        if item.Type == "punctuation" {
            // Punctuation attaches to previous word (no space)
            for _, alt := range item.Alternatives {
                b.WriteString(alt.Content)
            }
        } else {
            if b.Len() > 0 {
                b.WriteString(" ")
            }
            for _, alt := range item.Alternatives {
                b.WriteString(alt.Content)
            }
        }
    }
    return b.String()
}
```

### Speaker-Attributed Transcript

```go
func printSpeakerTranscript(result *models.TranscriptResult) {
    currentSpeaker := ""
    for _, item := range result.Results {
        speaker := item.Speaker
        if speaker == "" {
            for _, alt := range item.Alternatives {
                if alt.Speaker != "" {
                    speaker = alt.Speaker
                    break
                }
            }
        }

        if speaker != currentSpeaker && speaker != "" {
            if currentSpeaker != "" {
                fmt.Println()
            }
            fmt.Printf("\n[%s]: ", speaker)
            currentSpeaker = speaker
        }

        for _, alt := range item.Alternatives {
            if item.Type == "punctuation" {
                fmt.Print(alt.Content)
            } else {
                fmt.Printf(" %s", alt.Content)
            }
        }
    }
    fmt.Println()
}
```

### Notification Webhooks

Have Speechmatics POST results to your webhook when a job completes:

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    NotificationConfig: []models.NotificationEntry{
        {
            URL:      "https://your-server.com/webhook/speechmatics",
            Contents: []string{"transcript"},
            Method:   "post",
        },
    },
}
```

### Job Tracking Metadata

Attach metadata to jobs for later identification:

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    Tracking: &models.Tracking{
        Title:     "Customer Call #1234",
        Reference: "call-1234",
        Tags:      []string{"support", "billing"},
        Details: map[string]interface{}{
            "customer_id": "cust-5678",
            "agent":       "Jane Smith",
        },
    },
}
```

### SRT Subtitle Formatting

Control subtitle line length and wrapping:

```go
config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: models.TranscriptionConfig{Language: "en"},
    SRTOverrides: &models.SRTOverrides{
        MaxLineLength: 42,
        MaxLines:      2,
    },
}

// Get SRT output
srt, err := bc.GetTranscriptionSRT(ctx, jobID)
```
