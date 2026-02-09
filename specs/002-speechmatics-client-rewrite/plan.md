# Implementation Plan: Speechmatics Go Client Rewrite

**Branch**: `002-speechmatics-client-rewrite` | **Date**: 2025-02-09 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-speechmatics-client-rewrite/spec.md`

## Summary

Rewrite the Speechmatics Go client library to correctly implement the Speechmatics v2 API. The current implementation has critical protocol errors (fictional OAuth auth, wrong WebSocket message format, JSON-wrapped audio instead of binary, nonexistent message types) and is missing most API features (summarization, chapters, topics, translation, audio events, job management). The rewrite uses a shared auth/config base layer with separate `BatchClient` (HTTP) and `RealTimeClient` (WebSocket) implementations. Clean break — all old types removed.

## Technical Context

**Language/Version**: Go 1.24+
**Primary Dependencies**: `github.com/gorilla/websocket` (WebSocket client)
**Storage**: N/A (client library, no persistence)
**Testing**: `go test` with `net/http/httptest` for HTTP mocking, `gorilla/websocket` upgrader for WebSocket mocking
**Target Platform**: Server-side Go applications (Linux, macOS, Windows)
**Project Type**: Single project (Go library)
**Performance Goals**: N/A (thin client; performance bounded by network and API)
**Constraints**: Single external dependency (`gorilla/websocket`); thread-safe for concurrent use
**Scale/Scope**: ~11 Go source files across 2 packages (`client/`, `models/`), ~2500 LOC estimated

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. API Fidelity | PASS | All structs will match Speechmatics API JSON exactly; verified by round-trip serialization tests |
| II. Test-First Development | PASS | TDD with `httptest.NewServer` and mock WebSocket servers; >= 80% coverage target |
| III. Integration Testing | PASS | Contract tests for HTTP request/response, WebSocket lifecycle, JSON marshaling |
| IV. Documentation First | PASS | Godoc on all exports; examples in package docs; CLAUDE.md updated |
| V. Quality Standards | PASS | Error wrapping with `%w`; resource cleanup; no TODOs/FIXMEs; `go vet` clean |
| VI. Concurrency Safety | PASS | RWMutex for JWT caching; write mutex for WebSocket; context-managed goroutines |
| VII. Idiomatic Go | PASS | `New*` constructors; error returns; `context.Context` threading; accept interfaces |

No violations. Gate passes.

## Project Structure

### Documentation (this feature)

```text
specs/002-speechmatics-client-rewrite/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
client/
├── auth.go              # Shared auth base: API key, JWT temp keys, env vars
├── auth_test.go         # Auth tests with mock HTTP server
├── batch.go             # BatchClient: submit, status, results, list, delete
├── batch_test.go        # Batch tests with httptest
├── realtime.go          # RealTimeClient: WebSocket lifecycle, message dispatch
├── realtime_test.go     # RT tests with mock WebSocket server
├── errors.go            # Typed error types (APIError, WebSocketError)
└── errors_test.go       # Error type tests

models/
├── config.go            # ConnectionSettings, BatchJobConfig, TranscriptionConfig, AudioFormat, all sub-configs
├── config_test.go       # JSON serialization round-trip tests for all config types
├── batch_response.go    # TranscriptResult, chapters, topics, summary, translations, audio events
├── batch_response_test.go # Deserialization tests against real API JSON samples
├── realtime_messages.go # All RT message types: StartRecognition, AddTranscript, etc.
└── realtime_messages_test.go # RT message serialization tests

examples/
├── batch_example.go     # Updated batch transcription example
└── realtime_example.go  # Updated real-time transcription example

README.md                # Updated with new API, examples, and v2.0.0 changelog entry
```

**Structure Decision**: Single Go project with existing `client/` and `models/` package layout preserved. Files reorganized within packages: auth extracted to `auth.go`, errors to `errors.go`, models split into config/batch-response/realtime-messages for clarity.

## Complexity Tracking

No constitution violations to justify.
