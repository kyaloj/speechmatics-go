# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Agent Teams

Always use agent teams (parallel subagents via the Task tool) when working in this repository. Prefer spawning multiple agents in parallel for independent tasks. Always use the Opus 4.6 model (`model: "opus"`) for subagents.

## Build & Test Commands

```bash
go test ./...                          # Run all tests
go test -v ./client                    # Run client tests with verbose output
go test -v -run TestBatchClient ./client  # Run a single test
go test -cover ./...                   # Run tests with coverage
go test -race ./...                    # Run tests with race detector
go vet ./...                           # Static analysis
```

## Architecture

Go client library for the Speechmatics speech-to-text API v2.

### Authentication Layer (client/auth.go)

- `AuthProvider` interface with `GetToken(ctx) (string, error)`
- `APIKeyAuth` -- returns API key directly as Bearer token, env var fallback
- `JWTAuth` -- exchanges API key for JWT via management platform, RWMutex-cached, auto-refresh
- `ConnectionSettings` -- batch/realtime URLs and API key with env var fallback and Resolve()

### Batch Client (client/batch.go)

HTTP client for batch transcription. Uses AuthProvider for auth.
- `SubmitJob` -- multipart POST to /v2/jobs with config JSON + audio file
- `SubmitJobFromURL` -- POST with fetch_data, no audio upload
- `GetJobStatus` -- GET /v2/jobs/{id}, nested job response
- `GetTranscriptionResult` -- GET /v2/jobs/{id}/transcript?format=json-v2
- `ListJobs`, `DeleteJob`, `GetTranscriptionText`, `GetTranscriptionSRT`
- `GetFeatures` -- GET /v1/discovery/features

### Real-Time Client (client/realtime.go)

WebSocket client using gorilla/websocket. Uses AuthProvider for auth.
- `Connect` -- WebSocket with Bearer auth header
- `StartRecognition` -- JSON text frame with audio_format + transcription_config
- `SendAudio` -- binary WebSocket frames with seq_no tracking
- `SendEndOfStream` -- EndOfStream with last_seq_no
- 13 typed callbacks for all server message types
- `ForceEndOfUtterance`, `SetRecognitionConfig` mid-session
- `WaitForEndOfTranscript` with context cancellation
- Thread-safe via write mutex

### Models (models/)

- `config.go` -- BatchJobConfig, TranscriptionConfig, and all sub-configs (20 types)
- `batch_response.go` -- TranscriptResult and all response types (17+ types)
- `realtime_messages.go` -- All RT message types (19 types)

### Error Types (client/errors.go)

- `APIError` -- HTTP errors with status code, message, Unwrap() for error chaining
- `WebSocketCloseError` -- WebSocket close events with typed close codes

### Key API Details

- Auth: Direct API key as Bearer token (not OAuth)
- Batch API: /v2/jobs endpoints
- Real-time WebSocket: wss://{region}.rt.speechmatics.com/v2
- Audio: Binary WebSocket frames (not JSON-wrapped)
- Session end: EndOfStream with last_seq_no (not StopRecognition)
- Feature activation: Empty struct pointers (e.g., &SentimentAnalysisConfig{})

## Active Technologies
- Go 1.24+ + `github.com/spf13/cobra` (CLI framework), `gopkg.in/yaml.v3` (config parsing), existing `github.com/gorilla/websocket` (003-speechmatics-cli)
- N/A (CLI tool, no persistence beyond config file) (003-speechmatics-cli)

## Recent Changes
- 003-speechmatics-cli: Added Go 1.24+ + `github.com/spf13/cobra` (CLI framework), `gopkg.in/yaml.v3` (config parsing), existing `github.com/gorilla/websocket`
