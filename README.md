# speechmatics-go

A Go client library and CLI for the [Speechmatics](https://www.speechmatics.com/) speech-to-text API v2. Use it as a Go package for batch and real-time transcription, or as a standalone command-line tool.

[![Go Reference](https://pkg.go.dev/badge/github.com/jsgoecke/speechmatics-go.svg)](https://pkg.go.dev/github.com/jsgoecke/speechmatics-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/jsgoecke/speechmatics-go)](https://goreportcard.com/report/github.com/jsgoecke/speechmatics-go)
[![CI](https://github.com/jsgoecke/speechmatics-go/actions/workflows/ci.yml/badge.svg)](https://github.com/jsgoecke/speechmatics-go/actions/workflows/ci.yml)

## CLI

Pre-built binaries are available on the [Releases](https://github.com/jsgoecke/speechmatics-go/releases) page for:

| Platform | Architecture |
|----------|-------------|
| Linux | amd64, arm64 |
| macOS | amd64 (Intel), arm64 (Apple Silicon) |
| Windows | amd64, arm64 |

Download the binary for your platform, make it executable, and move it to your PATH:

```bash
chmod +x speechmatics-darwin-arm64
sudo mv speechmatics-darwin-arm64 /usr/local/bin/speechmatics
```

**macOS Gatekeeper:** macOS quarantines downloaded binaries from unidentified developers. If you see *"cannot be opened because the developer cannot be verified"*, remove the quarantine attribute:

```bash
xattr -d com.apple.quarantine /usr/local/bin/speechmatics
```

Alternatively, install from source (requires Go 1.24+):

```bash
go install github.com/jsgoecke/speechmatics-go/cmd/speechmatics@latest
```

### CLI Quick Start

```bash
# Set your API key
export SPEECHMATICS_API_KEY="your-api-key"

# Batch: submit an audio file and wait for the transcript
speechmatics batch submit --audio-file recording.wav --language en --wait

# Batch: get transcript in different formats
speechmatics batch transcript --job-id <id> --format text
speechmatics batch transcript --job-id <id> --format srt

# Real-time: stream audio over WebSocket
speechmatics rt transcribe --audio-file recording.raw --language en --encoding pcm_s16le --sample-rate 16000

# Feature discovery
speechmatics features --language en --output json
```

See the [CLI Reference](#cli-reference) section below for full details.

## Go Library

### Installation

```bash
go get github.com/jsgoecke/speechmatics-go
```

Requires Go 1.24+.

## Quick Start - Batch Transcription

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

	// Configure connection (reads SPEECHMATICS_API_KEY from env if APIKey is empty)
	settings := client.ConnectionSettings{
		BatchURL: "https://asr.api.speechmatics.com/v2",
	}
	settings.Resolve()

	auth := &client.APIKeyAuth{APIKey: os.Getenv("SPEECHMATICS_API_KEY")}
	bc := client.NewBatchClient(settings, auth)

	// Open audio file
	file, err := os.Open("audio.wav")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Configure and submit job
	config := models.BatchJobConfig{
		Type: "transcription",
		TranscriptionConfig: &models.TranscriptionConfig{
			Language: "en",
		},
	}

	jobID, err := bc.SubmitJob(ctx, config, file, "audio.wav")
	if err != nil {
		log.Fatal("Failed to submit job:", err)
	}
	fmt.Printf("Job submitted: %s\n", jobID)

	// Poll for completion
	for {
		status, err := bc.GetJobStatus(ctx, jobID)
		if err != nil {
			log.Fatal("Failed to get status:", err)
		}
		if status.Job.Status == "done" {
			break
		}
		if status.Job.Status == "rejected" {
			log.Fatal("Job rejected")
		}
		fmt.Printf("Status: %s\n", status.Job.Status)
		time.Sleep(5 * time.Second)
	}

	// Get transcript
	result, err := bc.GetTranscriptionResult(ctx, jobID)
	if err != nil {
		log.Fatal("Failed to get transcript:", err)
	}
	for _, r := range result.Results {
		for _, alt := range r.Alternatives {
			fmt.Print(alt.Content)
		}
	}
	fmt.Println()
}
```

## Quick Start - Real-Time Transcription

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

	settings := client.ConnectionSettings{
		RealtimeURL: "wss://eu2.rt.speechmatics.com/v2",
	}
	settings.Resolve()

	auth := &client.APIKeyAuth{APIKey: os.Getenv("SPEECHMATICS_API_KEY")}
	rtc := client.NewRealTimeClient(settings, auth)

	// Register callbacks for transcript messages
	rtc.OnAddTranscript(func(msg models.AddTranscriptMessage) {
		fmt.Printf("[Final] %s\n", msg.Metadata.Transcript)
	})
	rtc.OnAddPartialTranscript(func(msg models.AddPartialTranscriptMessage) {
		fmt.Printf("[Partial] %s\n", msg.Metadata.Transcript)
	})
	rtc.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
		fmt.Println("Transcript complete.")
	})

	// Connect via WebSocket
	if err := rtc.Connect(ctx); err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer rtc.Close()

	// Start recognition session
	audioFormat := models.AudioFormat{
		Type:       "file",
	}
	transcriptionConfig := models.TranscriptionConfig{
		Language:       "en",
		EnablePartials: true,
	}
	if err := rtc.StartRecognition(ctx, audioFormat, transcriptionConfig); err != nil {
		log.Fatal("Failed to start recognition:", err)
	}

	// Stream audio in chunks
	file, _ := os.Open("audio.wav")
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
			log.Fatal("Failed to send audio:", err)
		}
	}

	// Signal end of audio and wait for final transcript
	rtc.SendEndOfStream()
	rtc.WaitForEndOfTranscript(ctx)
}
```

## Authentication

### Direct API Key

The simplest authentication method -- pass the API key directly as a Bearer token:

```go
auth := &client.APIKeyAuth{APIKey: "your-api-key"}

// Or read from environment variable automatically:
// export SPEECHMATICS_API_KEY="your-api-key"
auth := &client.APIKeyAuth{} // reads SPEECHMATICS_API_KEY from env
```

### JWT Authentication

For enhanced security, exchange a long-lived API key for a short-lived JWT:

```go
auth := &client.JWTAuth{
    APIKey: "your-long-lived-key",
    TTL:    3600,   // Token lifetime in seconds (1 hour)
    Type:   "batch", // "batch" or "rt" for real-time
}
```

The JWT is cached and automatically refreshed before expiration.

## Configuration Reference

| Type | Description |
|------|-------------|
| `client.ConnectionSettings` | Batch/realtime URLs, API key, env var fallback via `Resolve()` |
| `client.APIKeyAuth` | Direct API key authentication |
| `client.JWTAuth` | JWT exchange authentication with auto-refresh |
| `client.NoAuth` | No authentication (for local appliance mode) |
| `models.BatchJobConfig` | Top-level batch job config: type, transcription, notification |
| `models.TranscriptionConfig` | Language, diarization, operating point, additional vocab, features |
| `models.SentimentAnalysisConfig` | Enable sentiment analysis (empty struct pointer) |
| `models.SummarizationConfig` | Enable summarization |
| `models.AutoChaptersConfig` | Enable auto chapters |
| `models.TopicDetectionConfig` | Enable topic detection |
| `models.TranslationConfig` | Translation target languages |
| `models.AudioEventsConfig` | Audio event detection |
| `models.AudioFormat` | Real-time audio format (type, encoding, sample rate) |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SPEECHMATICS_API_KEY` | API key for authentication | (required) |
| `SPEECHMATICS_BATCH_URL` | Batch API base URL | `https://asr.api.speechmatics.com/v2` |
| `SPEECHMATICS_RT_URL` | Real-time WebSocket URL | `wss://eu2.rt.speechmatics.com/v2` |

## Local Appliance

The CLI and library support Speechmatics on-premise batch appliances running in HTTP mode. The appliance runs as a Docker container and does not require cloud authentication.

### Running the Appliance

```bash
docker run -it \
  -v /license/license.json:/license.json \
  -v /config/config.json:/config.json \
  -p 18000:18000 -p 8001:8001 \
  speechmaticspublic.azurecr.io/batch-asr-transcriber-en:14.8.0 --run-mode http
```

### CLI Usage with Appliance

```bash
# Submit to a local appliance (no API key needed)
speechmatics batch submit --appliance --batch-url http://127.0.0.1:18000/v2 \
  --audio-file recording.wav --language en --wait
```

The `--appliance` flag:
- Skips authentication (no API key required)
- Generates client-side job IDs (alphanumeric)
- Adds the `job_info` form field required by the appliance

### Go Library Usage with Appliance

```go
settings := client.ConnectionSettings{
    BatchURL: "http://127.0.0.1:18000/v2",
}
settings.Resolve()

auth := &client.NoAuth{}
bc := client.NewBatchClient(settings, auth)
bc.ApplianceMode = true

// Submit job -- job ID is generated client-side
jobID, err := bc.SubmitJob(ctx, config, audioFile, "recording.wav")
```

## CLI Reference

### Batch Transcription

```bash
# Submit a local audio file and wait for results
speechmatics batch submit --audio-file recording.wav --language en --wait

# Submit from URL with text output
speechmatics batch submit --audio-url https://example.com/audio.wav --language en --wait --format text

# Check job status
speechmatics batch status --job-id <id>

# Get transcript in SRT format
speechmatics batch transcript --job-id <id> --format srt

# List recent jobs
speechmatics batch list --limit 10

# Delete a job
speechmatics batch delete --job-id <id>
```

### Real-Time Transcription

```bash
# Transcribe a raw audio file
speechmatics rt transcribe --audio-file recording.raw --language en --encoding pcm_s16le --sample-rate 16000

# Pipe audio from stdin
cat audio.raw | speechmatics rt transcribe --language en --encoding pcm_s16le --sample-rate 16000
```

### Feature Discovery

```bash
# List available features
speechmatics features

# Features for a specific language in JSON format
speechmatics features --language en --output json
```

### Configuration File

Create a config file at `~/.speechmatics/config.yaml`:

```yaml
api_key: "your-api-key"
batch_url: "https://asr.api.speechmatics.com/v2"
rt_url: "wss://eu2.rt.speechmatics.com/v2"
auth_mode: "apikey"
```

### Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--api-key` | Speechmatics API key | |
| `--batch-url` | Batch API base URL | `https://asr.api.speechmatics.com/v2` |
| `--rt-url` | Real-time WebSocket URL | `wss://eu2.rt.speechmatics.com/v2` |
| `--auth-mode` | Authentication mode (`apikey` or `jwt`) | `apikey` |
| `--jwt-ttl` | JWT token TTL in seconds | `3600` |
| `--jwt-type` | JWT token type (`batch` or `rt`) | `batch` |
| `--config` | Path to config file | `~/.speechmatics/config.yaml` |
| `--output` | Output format (`text`, `json`, `srt`) | `text` |
| `--quiet` | Suppress non-essential output | `false` |
| `--verbose` | Enable verbose/debug output | `false` |
| `--appliance` | Use local appliance mode (batch commands) | `false` |

Authentication is resolved in order of precedence: `--api-key` flag > `SPEECHMATICS_API_KEY` env var > config file.

## Testing

```bash
go test ./...              # Run all tests
go test -race ./...        # With race detector
go test -cover ./...       # With coverage
go test -v ./client        # Verbose client tests
go vet ./...               # Static analysis
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/your-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`go test ./...`)
5. Commit changes
6. Open a Pull Request

## License

This project is licensed under the MIT License -- see the [LICENSE](LICENSE) file for details.

## Development

```bash
make install-tools   # Install golangci-lint, gosec, govulncheck
make ci              # Full pipeline: lint, vet, security, test, build
make lint            # Run golangci-lint
make test            # Tests with race detector + coverage check (>= 80%)
make build           # Build CLI binary with version from git
make release         # Cross-compile for linux/darwin/windows amd64/arm64
make clean           # Remove build artifacts
```

## Changelog

### v2.0.0 (Breaking Rewrite)

Complete rewrite of the Speechmatics Go client.

#### Breaking Changes
- Removed old `Client` type with fictional OAuth authentication
- Removed `AuthError`, `AuthToken`, and token refresh flow
- `BatchClient` and `RealTimeClient` now use `AuthProvider` interface
- All model types rewritten to match Speechmatics API v2 exactly
- Real-time client now sends binary audio frames (not JSON-wrapped)
- Real-time session ends with `EndOfStream` (not `StopRecognition`)

#### Added
- `AuthProvider` interface with `APIKeyAuth` and `JWTAuth` implementations
- Full batch API: sentiment analysis, summarization, auto chapters, topic detection, translation, audio events, language identification
- Full real-time API: 13 typed message callbacks, ForceEndOfUtterance, SetRecognitionConfig, WaitForEndOfTranscript
- Feature discovery via GET /v1/discovery/features
- Multiple transcript output formats (JSON, text, SRT)
- Batch job management (list, delete with force)
- Typed error types (APIError, WebSocketCloseError)
