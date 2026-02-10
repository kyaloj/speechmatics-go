# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Agent Teams

Always use agent teams (parallel subagents via the Task tool) when working in this repository. Prefer spawning multiple agents in parallel for independent tasks. Always use the Opus 4.6 model (`model: "opus"`) for subagents.

## Build & Test Commands

```bash
# Makefile targets (preferred)
make ci                                # Full pipeline: lint, vet, security, test, build
make lint                              # Run golangci-lint
make vet                               # Run go vet
make security                          # Run gosec + govulncheck
make test                              # Tests with race detector + coverage threshold
make build                             # Build CLI binary with version from git
make release                           # Cross-compile for linux/darwin amd64/arm64
make clean                             # Remove build artifacts
make install-tools                     # Install golangci-lint, gosec, govulncheck

# Direct Go commands
go test ./...                          # Run all tests
go test -v ./client                    # Run client tests with verbose output
go test -v -run TestBatchClient ./client  # Run a single test
go test -v ./cmd/speechmatics/         # Run CLI tests
go test -cover ./...                   # Run tests with coverage
go test -race ./...                    # Run tests with race detector
go vet ./...                           # Static analysis
go build -o speechmatics ./cmd/speechmatics/  # Build CLI binary
```

## Architecture

Go client library for the Speechmatics speech-to-text API v2.

### Authentication Layer (client/auth.go)

- `AuthProvider` interface with `GetToken(ctx) (string, error)`
- `APIKeyAuth` -- returns API key directly as Bearer token, env var fallback
- `JWTAuth` -- exchanges API key for JWT via management platform, RWMutex-cached, auto-refresh
- `NoAuth` -- no authentication, for local appliance mode
- `ConnectionSettings` -- batch/realtime URLs and API key with env var fallback and Resolve()

### Batch Client (client/batch.go)

HTTP client for batch transcription. Uses AuthProvider for auth.
- `ApplianceMode` -- when true, generates client-side job IDs and adds `job_info` form field for local appliance
- `SubmitJob` -- multipart POST to /v2/jobs with config JSON + audio file (+ job_info in appliance mode)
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

### CLI (cmd/speechmatics/)

Cobra-based CLI providing batch transcription, real-time transcription, and feature discovery commands.

**File layout:**
- `main.go` -- Root cobra command, global persistent flags (api-key, batch-url, rt-url, auth-mode, jwt-ttl, jwt-type, config, output, quiet, verbose), flag variable declarations
- `config.go` -- YAML config file loading (`~/.speechmatics/config.yaml`), `resolveAuth()` to build AuthProvider from flags/env/config with precedence: flag > env > config > default
- `output.go` -- Output formatting helpers for text, JSON, and SRT transcript formats
- `batch.go` -- Batch subcommands: submit, status, transcript, list, delete. Handles file/URL submission, polling with --wait, format selection
- `realtime.go` -- `rt transcribe` command. Streams audio from file or stdin over WebSocket, prints partial/final transcripts
- `features.go` -- `features` command for GET /v1/discovery/features with optional --language filter

**Test files:** `batch_test.go`, `realtime_test.go`, `features_test.go`, `config_test.go`, `output_test.go`

**Key patterns:**
- Cobra command tree: root -> batch (submit|status|transcript|list|delete), rt (transcribe), features
- Global flag vars declared at package level in `main.go`, bound as persistent flags on root command
- Config precedence: flag > environment variable > config file > default value
- Tests use `httptest.NewServer` mock servers to simulate Speechmatics API responses
- `resolveAuth()` returns either `APIKeyAuth` or `JWTAuth` based on --auth-mode flag

## Active Technologies
- Go 1.24+ + `github.com/spf13/cobra` (CLI framework), `gopkg.in/yaml.v3` (config parsing), existing `github.com/gorilla/websocket` (003-speechmatics-cli)
- N/A (CLI tool, no persistence beyond config file) (003-speechmatics-cli)

## Recent Changes
- 003-speechmatics-cli: Added Go 1.24+ + `github.com/spf13/cobra` (CLI framework), `gopkg.in/yaml.v3` (config parsing), existing `github.com/gorilla/websocket`
