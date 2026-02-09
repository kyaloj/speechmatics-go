# Feature Specification: Speechmatics Go Client Rewrite

**Feature Branch**: `002-speechmatics-client-rewrite`
**Created**: 2025-02-09
**Status**: Draft
**Input**: User description: "Rewrite Speechmatics Go client to match actual API based on API research"

## Clarifications

### Session 2025-02-09

- Q: Backward compatibility strategy for the rewrite? → A: Clean break — remove old Client/types entirely, no backward compatibility layer.
- Q: Client architecture pattern (independent vs shared base vs unified)? → A: Shared base — common auth/config layer used by both BatchClient and RealTimeClient.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Batch Transcription with Full Feature Set (Priority: P1)

A developer uses the Go client to submit an audio file for batch transcription with configuration options including language, diarization, sentiment analysis, summarization, and translation. They poll for job status and retrieve structured results containing transcripts, sentiment segments, chapters, topics, summaries, and translations.

**Why this priority**: Batch transcription is the core use case and the current implementation has the most complete (though still incomplete) coverage. Fixing and extending it delivers immediate value.

**Independent Test**: Can be fully tested by submitting a job to a mock HTTP server, polling status, and retrieving a full JSON response with all result types. Delivers value for any developer needing batch transcription.

**Acceptance Scenarios**:

1. **Given** a valid API key and audio file, **When** the developer submits a batch job with transcription config (language, diarization, operating point), **Then** the client sends a multipart POST to `/v2/jobs` with correctly nested JSON config and returns the job ID.
2. **Given** a submitted job, **When** the developer polls for status, **Then** the client returns the job status string from the nested `job.status` field.
3. **Given** a completed job, **When** the developer retrieves transcript results, **Then** the response is deserialized into typed structs covering: results (words, punctuation, entities), sentiment analysis (segments + summary), topics (segments + summary), chapters, summary, translations, and audio events.
4. **Given** a job config with summarization, topic detection, auto chapters, translation, and audio events enabled, **When** the job is submitted, **Then** the config JSON includes all corresponding config objects with correct field names and nesting.
5. **Given** a need to fetch remote audio, **When** the developer provides a `fetch_data` URL, **Then** the client submits the job without a `data_file` part and includes the fetch URL in the config JSON.
6. **Given** a need for webhook notifications, **When** the developer configures `notification_config`, **Then** the config JSON includes the notification array with URL, contents, method, and auth headers.

---

### User Story 2 - Real-Time Transcription with Correct Protocol (Priority: P1)

A developer uses the Go client to establish a WebSocket connection for real-time transcription, sending audio as binary frames and receiving typed transcript messages via callbacks.

**Why this priority**: The current real-time implementation has fundamental protocol errors (wrong message format for StartRecognition, JSON-wrapped audio instead of binary, nonexistent StopRecognition message). It is essentially non-functional against the real API.

**Independent Test**: Can be fully tested using a mock WebSocket server that validates the protocol exchange. Delivers value for any developer needing streaming transcription.

**Acceptance Scenarios**:

1. **Given** a valid API key and WebSocket URL, **When** the developer connects, **Then** the client opens a WebSocket to the correct path (`/v2`) with `Authorization: Bearer` header.
2. **Given** an open connection, **When** `StartRecognition` is sent, **Then** the message includes `audio_format` (type, encoding, sample_rate) and `transcription_config` (language, operating_point, diarization, enable_partials, max_delay, additional_vocab, translation, audio events, etc.).
3. **Given** an active session, **When** the developer sends audio data, **Then** the client transmits it as a binary WebSocket frame (not JSON-wrapped).
4. **Given** an active session, **When** the server sends `AddTranscript` and `AddPartialTranscript` messages, **Then** the client dispatches them to typed callbacks with deserialized result structs including words, punctuation, entities, speaker labels, and confidence scores.
5. **Given** an active session, **When** translation is enabled, **Then** the client handles `AddTranslation` and `AddPartialTranslation` messages via callbacks.
6. **Given** an active session, **When** the developer is done sending audio, **Then** the client sends `EndOfStream` with `last_seq_no` (not `StopRecognition`).
7. **Given** an active session, **When** the server sends `RecognitionStarted`, `AudioAdded`, `EndOfUtterance`, `AudioEventStarted`, `AudioEventEnded`, `Info`, `Warning`, or `Error` messages, **Then** the client dispatches them to appropriate typed callbacks.
8. **Given** an active session, **When** the developer calls `ForceEndOfUtterance`, **Then** the client sends the correct message to force transcript finalization.
9. **Given** an active session, **When** the developer calls `SetRecognitionConfig`, **Then** the client sends a reconfiguration message with allowed mid-session fields.

---

### User Story 3 - Correct Authentication (Priority: P1)

A developer authenticates with the Speechmatics API using either a direct API key or a temporary JWT, with support for environment variables.

**Why this priority**: The current base `Client` implements a fictional OAuth token exchange that does not exist in the Speechmatics API. Authentication must work correctly for any other feature to function.

**Independent Test**: Can be tested by verifying the `Authorization` header value sent in HTTP and WebSocket requests against a mock server.

**Acceptance Scenarios**:

1. **Given** an API key provided in `ConnectionSettings`, **When** any API request is made, **Then** the request includes `Authorization: Bearer <api_key>` (not `Basic`).
2. **Given** no API key in `ConnectionSettings`, **When** the client is created, **Then** it reads from the `SPEECHMATICS_API_KEY` environment variable.
3. **Given** a need for enhanced security, **When** the developer uses JWT auth, **Then** the client calls `POST https://mp.speechmatics.com/v1/api_keys` with the long-lived API key, TTL, and type (batch/rt) to obtain a temporary JWT.
4. **Given** a temporary JWT, **When** the JWT expires, **Then** the client automatically generates a new one before the next request.
5. **Given** separate batch and realtime URLs, **When** the developer configures the client, **Then** they can set `SPEECHMATICS_BATCH_URL` and `SPEECHMATICS_RT_URL` environment variables or explicit URL fields.

---

### User Story 4 - Batch Job Management (Priority: P2)

A developer lists, deletes, and manages batch transcription jobs.

**Why this priority**: These are supporting operations that round out the batch API coverage but are not required for the core submit-poll-retrieve workflow.

**Independent Test**: Can be tested independently by calling list/delete endpoints against a mock server.

**Acceptance Scenarios**:

1. **Given** existing jobs, **When** the developer lists jobs, **Then** the client calls `GET /v2/jobs` and returns a typed list of job summaries.
2. **Given** a job ID, **When** the developer deletes a job, **Then** the client calls `DELETE /v2/jobs/{id}` and returns success.
3. **Given** a running job, **When** the developer force-deletes it, **Then** the client calls `DELETE /v2/jobs/{id}?force=true`.
4. **Given** a completed job, **When** the developer requests the transcript in different formats, **Then** the client supports `format=json-v2`, `format=txt`, and `format=srt` query parameters.

---

### User Story 5 - Transcript Output Formats (Priority: P2)

A developer retrieves transcripts in multiple output formats (JSON, plain text, SRT subtitles).

**Why this priority**: Multiple output formats are commonly needed for different downstream consumers but are not blocking for the core workflow.

**Independent Test**: Can be tested by requesting each format from a mock server and verifying correct deserialization or raw text return.

**Acceptance Scenarios**:

1. **Given** a completed job, **When** the developer requests JSON format, **Then** the client returns a fully typed `TranscriptResult` struct.
2. **Given** a completed job, **When** the developer requests plain text format, **Then** the client returns the transcript as a string.
3. **Given** a completed job, **When** the developer requests SRT format, **Then** the client returns the SRT content as a string.

---

### User Story 6 - Region Support and Feature Discovery (Priority: P3)

A developer selects regional API endpoints and discovers available features programmatically.

**Why this priority**: Region support is important for production deployments but the client already works with any base URL. Feature discovery is a convenience.

**Independent Test**: Can be tested by configuring regional URLs and calling the discovery endpoint against a mock.

**Acceptance Scenarios**:

1. **Given** region-specific URLs, **When** the developer configures the client, **Then** they can specify separate batch and realtime base URLs targeting EU, US, or AU regions.
2. **Given** a need to discover capabilities, **When** the developer calls feature discovery, **Then** the client calls `GET /v1/discovery/features` and returns supported languages, features, and translation pairs.

---

### Edge Cases

- What happens when submitting a job with an audio file larger than 1 GB? The client MUST use `fetch_data` URL instead of direct upload.
- How does the client handle a `429 Too Many Requests` response? The client MUST surface the error with rate limit context.
- What happens when the WebSocket connection drops mid-session? The client MUST notify via the error callback and allow reconnection.
- How does the client handle unknown/new message types from the real-time API? The client MUST not crash; unknown messages MUST be logged or dispatched to a generic callback.
- What happens when `EndOfStream` is sent but the server hasn't finished processing? The client MUST wait for `EndOfTranscript` before closing.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The client MUST support batch job submission via multipart form data with nested `transcription_config` JSON matching the API format.
- **FR-002**: The client MUST support all batch transcription config options: language, operating_point, diarization (none/speaker/channel), domain, output_locale, additional_vocab (with sounds_like), enable_entities, punctuation_overrides, speaker_diarization_config, and channel_diarization_labels.
- **FR-003**: The client MUST support all batch speech intelligence configs: sentiment_analysis_config, summarization_config (content_type, summary_length, summary_type), auto_chapters_config, and topic_detection_config (with custom topics).
- **FR-004**: The client MUST support batch translation_config (target_languages, enable_partials).
- **FR-005**: The client MUST support batch audio_events_config, audio_filtering_config, transcript_filtering_config, language_identification_config.
- **FR-006**: The client MUST support fetch_data (remote URL audio), notification_config (webhooks), and tracking metadata on batch jobs.
- **FR-007**: The client MUST support batch job listing (GET /v2/jobs), deletion (DELETE /v2/jobs/{id} with optional force), and transcript retrieval in json-v2, txt, and srt formats.
- **FR-008**: The client MUST deserialize batch transcript responses into typed structs covering: results (word/punctuation/entity), sentiment_analysis, topics, chapters, summary, translations, audio_events, and audio_event_summary.
- **FR-009**: The real-time client MUST send StartRecognition with audio_format (type, encoding, sample_rate) and full transcription_config.
- **FR-010**: The real-time client MUST send audio as binary WebSocket frames.
- **FR-011**: The real-time client MUST send EndOfStream with last_seq_no to end a session (not StopRecognition).
- **FR-012**: The real-time client MUST handle all server message types: RecognitionStarted, AudioAdded, AddTranscript, AddPartialTranscript, AddTranslation, AddPartialTranslation, EndOfUtterance, EndOfTranscript, AudioEventStarted, AudioEventEnded, Info, Warning, Error.
- **FR-013**: The real-time client MUST support ForceEndOfUtterance and SetRecognitionConfig mid-session messages.
- **FR-014**: The real-time client MUST support all transcription_config fields: language, operating_point, enable_partials, enable_entities, max_delay, max_delay_mode, diarization, speaker_diarization_config, additional_vocab, punctuation_overrides, conversation_config, audio_filtering_config, transcript_filtering_config, translation_config, audio_events_config, channel_diarization_labels.
- **FR-015**: Authentication MUST use the API key directly as a Bearer token (not Basic auth, not OAuth token exchange).
- **FR-016**: The client MUST optionally support JWT temporary key generation via POST to mp.speechmatics.com/v1/api_keys with TTL, type, and automatic refresh.
- **FR-017**: The client MUST read API key from SPEECHMATICS_API_KEY environment variable when not explicitly provided.
- **FR-018**: The client MUST support separate batch and realtime base URLs configurable via SPEECHMATICS_BATCH_URL and SPEECHMATICS_RT_URL environment variables.
- **FR-019**: The client MUST support feature discovery via GET /v1/discovery/features.
- **FR-020**: All model structs MUST have JSON tags matching the Speechmatics API field names exactly.
- **FR-021**: The real-time client MUST support raw audio format (pcm_s16le, pcm_f32le, mulaw with sample_rate) and file-based audio format.
- **FR-022**: The real-time client MUST track audio sequence numbers for EndOfStream.last_seq_no.
- **FR-023**: `BatchClient` and `RealTimeClient` MUST share a common auth/config base layer for API key resolution, JWT management, and environment variable support. Each client extends this base with transport-specific logic.
- **FR-024**: The rewrite MUST be a clean break: all old types (`Client`, `AuthError`, `BatchTranscription`, `RealtimeTranscription`, `TranscriptionResult` from client.go) MUST be removed with no deprecation wrappers.
- **FR-025**: README.md MUST be updated to reflect the rewritten API (new usage examples, updated API reference, corrected configuration types) and MUST include a changelog entry for version 2.0.0 documenting the breaking rewrite.

### Key Entities

- **ConnectionSettings**: Base URLs (batch, realtime), API key, optional JWT config, region
- **BatchTranscriptionConfig**: Top-level job config with type, transcription_config, and all speech intelligence/translation/filtering/notification sub-configs
- **TranscriptionConfig**: Language, operating_point, diarization, additional_vocab, entities, punctuation, speaker config
- **AudioFormat**: Type (raw/file), encoding, sample_rate for real-time sessions
- **TranscriptResult**: Full response with results array, sentiment, topics, chapters, summary, translations, audio events
- **RealTimeMessage**: Union type covering all server-to-client message types with typed payloads
- **JWTAuth**: Temporary key generator with TTL, type, caching, and auto-refresh

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All batch API endpoints are accessible through the client (submit, status, results, list, delete, usage) with 100% of documented config options supported.
- **SC-002**: A developer can complete a full batch transcription workflow (submit, poll, retrieve results with sentiment/topics/chapters/summary/translations) using only this client library.
- **SC-003**: A developer can complete a full real-time transcription session (connect, start recognition, send binary audio, receive typed transcripts, end stream) using only this client library.
- **SC-004**: The real-time client correctly implements the WebSocket protocol such that it works against the actual Speechmatics API without protocol errors.
- **SC-005**: All model structs produce JSON that matches the Speechmatics API documentation exactly, verified by round-trip serialization tests.
- **SC-006**: Test coverage reaches 80% or higher across all packages.
- **SC-007**: The client handles all documented error scenarios (401, 403, 404, 429, WebSocket close codes) and surfaces them as typed errors.
- **SC-008**: A developer can switch between direct API key auth and JWT temporary key auth without changing their application logic beyond configuration.

## Assumptions

- The Speechmatics API v2 is the target version and no v3 migration is expected in the near term.
- The client targets server-side Go applications (not browser/WASM).
- Regional endpoint selection is the developer's responsibility; the client does not auto-detect the nearest region.
- The existing module path `github.com/jsgoecke/speechmatics-go` and package structure (`client/`, `models/`) will be preserved, though internal types will change significantly.
- This is a clean-break rewrite: the old base `Client`, `AuthError`, `AuthToken`, and fictional OAuth flow will be deleted entirely with no deprecation path or backward compatibility layer.
- `BatchClient` and `RealTimeClient` MUST share a common auth/config base layer that handles API key resolution, JWT temporary key management, and environment variable reading. Each client extends this base with its transport-specific logic (HTTP for batch, WebSocket for realtime).
- Rate limiting is handled by surfacing errors to the caller, not by automatic retry/backoff within the client.
