# Tasks: Speechmatics Go Client Rewrite

**Branch**: `002-speechmatics-client-rewrite` | **Date**: 2025-02-09 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

---

## Phase 0: Setup

### Task 0.1 — Remove old implementation (clean break)

**Priority**: P0 (blocker)
**FR**: FR-024
**Files**: `client/client.go`, `models/config.go`, `models/models.go`, `models/config_test.go`
**Depends on**: Nothing

Delete the old base `Client` struct, `AuthError`, `AuthToken`, the fictional OAuth `ensureValidToken` flow, `makeAuthenticatedRequest`, and all placeholder batch/realtime methods from `client/client.go`. Remove old model types that will be replaced (`BatchTranscription`, `RealtimeTranscription`, `TranscriptionResult` from the old models). Remove `models/config_test.go` (broken, uses old flat field names). Preserve the `client/` and `models/` package directories.

**Acceptance**:
- [ ] `client/client.go` is removed or emptied (only package declaration remains if needed)
- [ ] Old model types are removed from `models/`
- [ ] `models/config_test.go` (broken test) is removed
- [ ] Existing `BatchClient` and `RealTimeClient` files are preserved (will be rewritten in later tasks)
- [ ] `go build ./...` compiles (may have unused import warnings, that's OK temporarily)

---

### Task 0.2 — Implement error types

**Priority**: P0 (blocker)
**FR**: SC-007
**Files**: `client/errors.go`, `client/errors_test.go`
**Depends on**: Task 0.1

Implement `APIError` and `WebSocketCloseError` per data-model.md. Both implement the `error` interface. `APIError` supports `Unwrap()` for error chaining. Write tests: `Error()` string formatting, `Unwrap()` behavior, `errors.As` type assertions.

**Acceptance**:
- [ ] `APIError` has `StatusCode`, `Message`, `Err` fields
- [ ] `APIError.Error()` returns formatted string with HTTP status code
- [ ] `APIError.Unwrap()` returns inner error
- [ ] `WebSocketCloseError` has `Code`, `Type`, `Reason` fields
- [ ] `WebSocketCloseError.Error()` returns formatted string with close code
- [ ] Tests cover all branches including nil inner error
- [ ] `errors.As` works correctly with `APIError`

---

## Phase 1: Models (data-model.md)

### Task 1.1 — Implement batch job config models

**Priority**: P1
**FR**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-020
**Files**: `models/config.go`, `models/config_test.go`
**Depends on**: Task 0.1

Implement all batch job configuration structs per data-model.md: `BatchJobConfig`, `TranscriptionConfig`, `AdditionalVocabItem`, `SpeakerDiarizationConfig`, `ChannelDiarizationLabel`, `PunctuationOverrides`, `SentimentAnalysisConfig`, `AutoChaptersConfig`, `SummarizationConfig`, `TopicDetectionConfig`, `TranslationConfig`, `LanguageIdentificationConfig`, `AudioEventsConfig`, `AudioFilteringConfig`, `TranscriptFilteringConfig`, `Replacement`, `FetchData`, `NotificationEntry`, `Tracking`, `SRTOverrides`.

Write JSON round-trip tests: marshal to JSON, verify field names match API, unmarshal back and compare. Test presence-based activation (empty struct pointer serializes to `{}`). Test `omitempty` behavior (nil pointers omitted).

**Acceptance**:
- [ ] All 20 config types implemented with correct JSON tags
- [ ] `SentimentAnalysisConfig{}` serializes to `{}`
- [ ] `AutoChaptersConfig{}` serializes to `{}`
- [ ] Nil pointer fields are omitted from JSON
- [ ] Round-trip marshal/unmarshal preserves all field values
- [ ] Full `BatchJobConfig` with all sub-configs produces correct nested JSON

---

### Task 1.2 — Implement batch response models

**Priority**: P1
**FR**: FR-008, FR-020
**Files**: `models/batch_response.go`, `models/batch_response_test.go`
**Depends on**: Task 1.1 (shares types like `TranslationSegment`, `AudioEvent`)

Implement all batch response structs per data-model.md: `TranscriptResult`, `JobInfo`, `ResultItem`, `Alternative`, `SentimentAnalysis`, `SentimentSegment`, `SentimentSummary`, `SentimentCounts`, `SpeakerSentimentCounts`, `Topics`, `TopicSegment`, `TopicItem`, `Chapter`, `Summary`, `TranslationSegment`, `AudioEvent`, `AudioEventStats`.

Write deserialization tests using sample JSON from contracts/batch-api.md. Test full response with all optional sections present. Test response with only basic transcript (no intelligence features). Test self-referential `ResultItem` (entity with `spoken_form`/`written_form`).

**Acceptance**:
- [ ] All 17 response types implemented with correct JSON tags
- [ ] Full API response JSON deserializes correctly into `TranscriptResult`
- [ ] `SpeakerSentimentCounts` embedding flattens correctly in JSON
- [ ] Entity `ResultItem` with nested `SpokenForm`/`WrittenForm` deserializes correctly
- [ ] `Translations` map[string][]TranslationSegment deserializes correctly
- [ ] `AudioEventSummary` map[string]AudioEventStats deserializes correctly

---

### Task 1.3 — Implement real-time message models

**Priority**: P1
**FR**: FR-009, FR-012, FR-013, FR-014, FR-020, FR-021
**Files**: `models/realtime_messages.go`, `models/realtime_messages_test.go`
**Depends on**: Task 1.1 (shares sub-config types)

Implement all real-time message structs per data-model.md:
- Audio format: `AudioFormat`
- RT config: `RTTranscriptionConfig`, `ConversationConfig`
- Client→Server: `StartRecognitionMessage`, `EndOfStreamMessage`, `ForceEndOfUtteranceMessage`, `SetRecognitionConfigMessage`
- Server→Client: `RecognitionStartedMessage`, `LanguagePackInfo`, `AudioAddedMessage`, `TranscriptMessage`, `TranscriptMetadata`, `TranslationMessage`, `EndOfUtteranceMessage`, `EndOfTranscriptMessage`, `AudioEventMessage`, `InfoMessage`, `WarningMessage`, `ErrorMessage`

Write JSON serialization tests for all client→server messages (marshal). Write deserialization tests for all server→client messages (unmarshal from sample JSON per contracts/realtime-api.md). Verify `RTTranscriptionConfig` does NOT embed `TranscriptionConfig` and serializes fields at the same level.

**Acceptance**:
- [ ] All 18 real-time message types implemented with correct JSON tags
- [ ] `StartRecognitionMessage` serializes with `audio_format` and `transcription_config` at correct nesting
- [ ] `RTTranscriptionConfig` fields serialize at the same level (no nested `transcription_config` key)
- [ ] `EndOfStreamMessage` includes `last_seq_no`
- [ ] All server→client messages deserialize correctly from sample JSON
- [ ] `TranscriptMessage` reuses batch `ResultItem` type

---

## Phase 2: Authentication (User Story 3)

### Task 2.1 — Implement ConnectionSettings and AuthProvider

**Priority**: P1
**FR**: FR-015, FR-017, FR-018, FR-023
**Files**: `client/auth.go`, `client/auth_test.go`
**Depends on**: Task 0.2

Implement `ConnectionSettings` with env var fallbacks (`SPEECHMATICS_API_KEY`, `SPEECHMATICS_BATCH_URL`, `SPEECHMATICS_RT_URL`). Implement `AuthProvider` interface with `GetToken(ctx) (string, error)`. Implement `APIKeyAuth` that returns API key directly as Bearer token with env var fallback. Write tests: explicit API key, env var fallback, missing API key error, default URLs.

**Acceptance**:
- [ ] `ConnectionSettings` resolves `APIKey` from env when field is empty
- [ ] `ConnectionSettings` resolves `BatchURL` from `SPEECHMATICS_BATCH_URL` env var
- [ ] `ConnectionSettings` resolves `RealtimeURL` from `SPEECHMATICS_RT_URL` env var
- [ ] `APIKeyAuth.GetToken()` returns API key directly
- [ ] `APIKeyAuth.GetToken()` falls back to env var
- [ ] `APIKeyAuth.GetToken()` returns error when no key available
- [ ] Tests use `t.Setenv()` for env var testing (auto-cleanup)

---

### Task 2.2 — Implement JWTAuth

**Priority**: P1
**FR**: FR-016, FR-023
**Files**: `client/auth.go`, `client/auth_test.go`
**Depends on**: Task 2.1

Implement `JWTAuth` that exchanges long-lived API key for short-lived JWT via `POST {ManagementPlatformURL}/v1/api_keys?type={batch|rt}` with `{"ttl": N}` body. Cache token with `sync.RWMutex`. Auto-refresh before expiry (safety margin). Write tests with `httptest.NewServer` mock: successful token exchange, caching behavior, refresh on expiry, concurrent access, HTTP error handling.

**Acceptance**:
- [ ] `JWTAuth.GetToken()` calls management platform with correct URL, method, body, and auth header
- [ ] Response `key_value` is returned and cached
- [ ] Subsequent calls return cached token without HTTP request
- [ ] Expired token triggers re-fetch
- [ ] `sync.RWMutex` protects concurrent access
- [ ] HTTP errors return wrapped `APIError`
- [ ] Management platform URL defaults to `https://mp.speechmatics.com`
- [ ] `go test -race` passes

---

## Phase 3: Batch Client (User Stories 1, 4, 5)

### Task 3.1 — Implement BatchClient core (submit, status, results)

**Priority**: P1
**FR**: FR-001, FR-007, FR-008, FR-023
**Files**: `client/batch.go`, `client/batch_test.go`
**Depends on**: Task 1.1, Task 1.2, Task 2.1

Rewrite `BatchClient` using `AuthProvider` for auth (not direct API key). Implement:
- `NewBatchClient(settings ConnectionSettings, auth AuthProvider) *BatchClient`
- `SubmitJob(ctx, config BatchJobConfig, audioReader io.Reader, filename string) (string, error)` — multipart POST to `/v2/jobs`
- `SubmitJobFromURL(ctx, config BatchJobConfig) (string, error)` — POST with `fetch_data`, no audio file
- `GetJobStatus(ctx, jobID string) (*JobInfo, error)` — GET `/v2/jobs/{id}`
- `GetTranscriptionResult(ctx, jobID string) (*TranscriptResult, error)` — GET `/v2/jobs/{id}/transcript?format=json-v2`

Write tests with `httptest.NewServer`: verify multipart body structure, config JSON nesting, Authorization header, response deserialization, error handling (401, 404, 429).

**Acceptance**:
- [ ] `SubmitJob` sends multipart form with `data_file` and `config` parts
- [ ] `config` JSON has correct nesting (type, transcription_config, sub-configs)
- [ ] `SubmitJobFromURL` omits `data_file` part when `FetchData` is set
- [ ] Authorization header is `Bearer <token>` from AuthProvider
- [ ] `GetJobStatus` returns `JobInfo` from nested `job` field
- [ ] `GetTranscriptionResult` deserializes full `TranscriptResult`
- [ ] API errors return `*APIError` with correct status code
- [ ] Resources cleaned up (`resp.Body.Close()`)

---

### Task 3.2 — Implement BatchClient management (list, delete, formats)

**Priority**: P2
**FR**: FR-007
**Files**: `client/batch.go`, `client/batch_test.go`
**Depends on**: Task 3.1

Add to `BatchClient`:
- `ListJobs(ctx, limit int, createdBefore string) ([]JobInfo, error)` — GET `/v2/jobs`
- `DeleteJob(ctx, jobID string, force bool) error` — DELETE `/v2/jobs/{id}`
- `GetTranscriptionText(ctx, jobID string) (string, error)` — GET `/v2/jobs/{id}/transcript?format=txt`
- `GetTranscriptionSRT(ctx, jobID string) (string, error)` — GET `/v2/jobs/{id}/transcript?format=srt`

Write tests: list pagination params, force delete query param, text/SRT response handling, error cases.

**Acceptance**:
- [ ] `ListJobs` passes `limit` and `created_before` query params
- [ ] `ListJobs` returns `[]JobInfo` from `jobs` array
- [ ] `DeleteJob` calls correct endpoint with optional `?force=true`
- [ ] `GetTranscriptionText` returns raw text body
- [ ] `GetTranscriptionSRT` returns raw SRT body
- [ ] All methods use AuthProvider for auth

---

## Phase 4: Real-Time Client (User Story 2)

### Task 4.1 — Implement RealTimeClient connection and lifecycle

**Priority**: P1
**FR**: FR-009, FR-010, FR-011, FR-022, FR-023
**Files**: `client/realtime.go`, `client/realtime_test.go`
**Depends on**: Task 1.3, Task 2.1

Rewrite `RealTimeClient` using `AuthProvider` for auth. Implement:
- `NewRealTimeClient(settings ConnectionSettings, auth AuthProvider) *RealTimeClient`
- `Connect(ctx) error` — Open WebSocket to RealtimeURL with Bearer auth header
- `StartRecognition(ctx, audioFormat AudioFormat, config RTTranscriptionConfig) error` — Send StartRecognition JSON
- `SendAudio(data []byte) error` — Send binary WebSocket frame, increment seq_no
- `SendEndOfStream() error` — Send EndOfStream with tracked `last_seq_no`
- `Close() error` — Close WebSocket connection
- Internal: reader goroutine that dispatches incoming messages to callbacks

Write tests with mock WebSocket server (httptest + gorilla upgrader): connection with auth header, StartRecognition message format, binary audio frames, EndOfStream with correct seq_no, graceful shutdown.

**Acceptance**:
- [ ] WebSocket connects to correct URL with `Authorization: Bearer` header
- [ ] `StartRecognition` sends correct JSON with `audio_format` and `transcription_config`
- [ ] `SendAudio` sends binary frames (not JSON)
- [ ] Sequence number increments with each `SendAudio` call
- [ ] `SendEndOfStream` includes correct `last_seq_no`
- [ ] Write operations use mutex for thread safety
- [ ] Reader goroutine starts after `Connect` and stops on `Close`
- [ ] `go test -race` passes

---

### Task 4.2 — Implement RealTimeClient message dispatch and callbacks

**Priority**: P1
**FR**: FR-012, FR-013, FR-014
**Files**: `client/realtime.go`, `client/realtime_test.go`
**Depends on**: Task 4.1

Implement callback registration and message dispatch for all 13 server→client message types:
- `OnRecognitionStarted(func(RecognitionStartedMessage))`
- `OnAudioAdded(func(AudioAddedMessage))`
- `OnTranscript(func(TranscriptMessage))` — for `AddTranscript`
- `OnPartialTranscript(func(TranscriptMessage))` — for `AddPartialTranscript`
- `OnTranslation(func(TranslationMessage))` — for `AddTranslation`
- `OnPartialTranslation(func(TranslationMessage))` — for `AddPartialTranslation`
- `OnEndOfUtterance(func(EndOfUtteranceMessage))`
- `OnEndOfTranscript(func(EndOfTranscriptMessage))`
- `OnAudioEventStarted(func(AudioEventMessage))`
- `OnAudioEventEnded(func(AudioEventMessage))`
- `OnInfo(func(InfoMessage))`
- `OnWarning(func(WarningMessage))`
- `OnError(func(ErrorMessage))`

Implement `ForceEndOfUtterance(ctx) error` and `SetRecognitionConfig(ctx, config RTTranscriptionConfig) error`.

Implement `WaitForEndOfTranscript(ctx) error` — blocks until `EndOfTranscript` received.

Handle unknown message types gracefully (log or dispatch to generic callback, don't crash).

Write tests: each callback type dispatched correctly, unknown message doesn't crash, ForceEndOfUtterance message format, SetRecognitionConfig message format, WaitForEndOfTranscript blocks then returns.

**Acceptance**:
- [ ] All 13 server message types dispatched to correct typed callbacks
- [ ] Unknown message type does not panic
- [ ] `ForceEndOfUtterance` sends correct JSON message
- [ ] `SetRecognitionConfig` sends correct JSON with `transcription_config`
- [ ] `WaitForEndOfTranscript` blocks until `EndOfTranscript` received or context cancelled
- [ ] Callbacks are thread-safe (invoked from reader goroutine)
- [ ] `go test -race` passes

---

## Phase 5: Feature Discovery (User Story 6)

### Task 5.1 — Implement feature discovery

**Priority**: P3
**FR**: FR-019
**Files**: `client/batch.go`, `client/batch_test.go`
**Depends on**: Task 3.1

Add to `BatchClient`:
- `GetFeatures(ctx) (*DiscoveryFeatures, error)` — GET `/v1/discovery/features`

Add `DiscoveryFeatures` response model to `models/batch_response.go` with language/feature/translation pair data.

Write tests: mock response deserialization, error handling.

**Acceptance**:
- [ ] `GetFeatures` calls correct endpoint with auth
- [ ] Response deserialized into typed struct
- [ ] Error handling consistent with other BatchClient methods

---

## Phase 6: Examples and Documentation

### Task 6.1 — Update examples

**Priority**: P1
**FR**: FR-025
**Files**: `examples/batch_example.go`, `examples/realtime_example.go`
**Depends on**: Task 3.1, Task 4.2

Rewrite both examples to use the new API per quickstart.md:
- `batch_example.go`: ConnectionSettings, NewBatchClient, SubmitJob, poll GetJobStatus, GetTranscriptionResult with sentiment/summary/topics/chapters
- `realtime_example.go`: ConnectionSettings, NewRealTimeClient, Connect, register callbacks, StartRecognition with AudioFormat and RTTranscriptionConfig, SendAudio loop, SendEndOfStream, WaitForEndOfTranscript

Both examples must compile (`go build ./examples/...`).

**Acceptance**:
- [ ] Both examples compile successfully
- [ ] `batch_example.go` demonstrates full feature set (all intelligence configs)
- [ ] `realtime_example.go` demonstrates correct protocol (binary audio, callbacks, EndOfStream)
- [ ] Examples use env vars for API key (not hardcoded)

---

### Task 6.2 — Update README.md and CLAUDE.md

**Priority**: P1
**FR**: FR-025
**Files**: `README.md`, `CLAUDE.md`
**Depends on**: Task 6.1

Update `README.md`:
- New installation instructions
- Updated API overview (BatchClient + RealTimeClient with shared auth)
- Quick start examples for batch and real-time
- Full configuration reference
- v2.0.0 changelog entry documenting the breaking rewrite

Update `CLAUDE.md`:
- Reflect new architecture (AuthProvider interface, no base Client)
- Update file descriptions
- Remove known issue about broken config_test.go

**Acceptance**:
- [ ] README has correct usage examples matching new API
- [ ] README includes v2.0.0 changelog entry
- [ ] CLAUDE.md reflects new architecture accurately
- [ ] No references to old Client, AuthToken, or OAuth flow

---

## Phase 7: Quality Gates

### Task 7.1 — Coverage and quality verification

**Priority**: P1
**FR**: SC-005, SC-006, SC-007
**Files**: All test files
**Depends on**: All previous tasks

Run full quality gate:
1. `go vet ./...` — must pass clean
2. `go test ./...` — all tests must pass
3. `go test -cover ./...` — coverage >= 80% per package
4. `go test -race ./...` — no data races
5. Verify no TODOs, FIXMEs, or placeholder code
6. Verify all exported symbols have Godoc comments

Fix any gaps discovered during verification.

**Acceptance**:
- [ ] `go vet ./...` passes with no warnings
- [ ] `go test ./...` passes (0 failures)
- [ ] `go test -cover ./...` shows >= 80% for `client/` and `models/`
- [ ] `go test -race ./...` passes (0 races)
- [ ] `grep -rn "TODO\|FIXME" client/ models/` returns nothing
- [ ] All exported symbols have Godoc comments

---

## Task Dependency Graph

```
Task 0.1 (clean break)
  ├── Task 0.2 (error types)
  │     └── Task 2.1 (ConnectionSettings + AuthProvider + APIKeyAuth)
  │           ├── Task 2.2 (JWTAuth)
  │           ├── Task 3.1 (BatchClient core)
  │           │     ├── Task 3.2 (BatchClient management)
  │           │     ├── Task 5.1 (feature discovery)
  │           │     └── Task 6.1 (examples) ←──────────┐
  │           └── Task 4.1 (RT connection + lifecycle)  │
  │                 └── Task 4.2 (RT callbacks)  ───────┘
  ├── Task 1.1 (batch config models)
  │     ├── Task 1.2 (batch response models)
  │     └── Task 1.3 (RT message models)
  └── (all) → Task 6.2 (README + CLAUDE.md) → Task 7.1 (quality gates)
```

---

## Summary

| Phase | Tasks | Priority | Est. Scope |
|-------|-------|----------|------------|
| 0: Setup | 0.1, 0.2 | P0 | ~150 LOC |
| 1: Models | 1.1, 1.2, 1.3 | P1 | ~800 LOC |
| 2: Auth | 2.1, 2.2 | P1 | ~300 LOC |
| 3: Batch Client | 3.1, 3.2 | P1/P2 | ~500 LOC |
| 4: RT Client | 4.1, 4.2 | P1 | ~600 LOC |
| 5: Discovery | 5.1 | P3 | ~100 LOC |
| 6: Examples/Docs | 6.1, 6.2 | P1 | ~250 LOC |
| 7: Quality | 7.1 | P1 | — |
| **Total** | **14 tasks** | | **~2700 LOC** |
