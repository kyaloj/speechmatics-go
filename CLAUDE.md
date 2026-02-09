# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Agent Teams

Always use agent teams (parallel subagents via the Task tool) when working in this repository. Prefer spawning multiple agents in parallel for independent tasks such as researching different parts of the codebase, running tests while editing files, or exploring multiple approaches simultaneously. Always use the Opus 4.6 model (`model: "opus"`) for subagents.

## Build & Test Commands

```bash
go test ./...                          # Run all tests
go test -v ./client                    # Run client tests with verbose output
go test -v -run TestAuthTokenRequest ./client  # Run a single test
go test -cover ./...                   # Run tests with coverage
go vet ./...                           # Static analysis
```

**Known issue:** `models/config_test.go` has compilation errors — `TestBatchTranscriptionConfig` uses old flat field names (`Language`, `DiarizationEnabled`, etc.) that no longer exist on `BatchTranscriptionConfig` after it was refactored to use a nested `TranscriptionConfig` struct. The `client/` tests pass fine.

## Architecture

This is a Go client library for the Speechmatics speech-to-text API with two operation modes:

### Two Client Layers

There are **two separate client implementations** that coexist in the `client/` package:

1. **Base `Client`** (`client/client.go`) — Handles OAuth-style auth (API key → Bearer token exchange with automatic refresh via `ensureValidToken`). Contains `makeAuthenticatedRequest` helper and placeholder batch/realtime methods. Uses `models.AuthToken` with mutex-protected caching.

2. **`BatchClient`** (`client/batch.go`) — Standalone HTTP client for batch transcription. Does **not** use the base `Client` or its auth flow — instead passes `APIKey` directly as a Bearer token in request headers. Implements `SubmitJob` (multipart upload), `GetJobStatus`, and `GetTranscriptionResults`.

3. **`RealTimeClient`** (`client/realtime.go`) — WebSocket-based client using gorilla/websocket. Also does **not** use the base `Client` auth. Runs two goroutines: a `reader` for incoming messages dispatched to a callback, and a `writer` for keepalive pings. Thread safety via `writeMutex`.

The base `Client` and the `BatchClient`/`RealTimeClient` are not yet integrated — they have overlapping responsibility for auth and API interaction.

### Models

- `models/config.go` — Connection settings, auth token, and transcription configs. `BatchTranscriptionConfig` uses a nested `TranscriptionConfig` struct matching the API's JSON format. `SentimentAnalysisConfig` is an empty struct (presence alone enables the feature).
- `models/models.go` — Response types: `TranscriptResult`, `TranscriptItem`, `Alternative`, `SentimentAnalysis`, and related structs.

### Key API Details

- Batch API base path: `/jobs` (submit), `/jobs/{id}` (status), `/jobs/{id}/transcript` (results)
- Real-time WebSocket path: `/v2/realtime`
- Diarization is enabled via the string value `"speaker"` (not a boolean)
- Sentiment analysis is enabled by including an empty `sentiment_analysis_config` object in the request
- Batch config JSON nests transcription settings under `transcription_config`
- Additional vocab items use `AdditionalVocabItem{Content: "word"}` struct format
