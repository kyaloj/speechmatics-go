# Phase 0 Research: Speechmatics Go Client Rewrite

**Branch**: `002-speechmatics-client-rewrite` | **Date**: 2025-02-09 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

## Research Area 1: Speechmatics Authentication Model

### Findings

The Speechmatics API uses a direct API key as a Bearer token for authentication. Requests include the header `Authorization: Bearer <api_key>` where the API key is the long-lived key generated from the Speechmatics portal. There is no OAuth token exchange, no client ID/secret flow, and no `/v1/auth/token` endpoint.

For environments requiring short-lived credentials, Speechmatics provides an optional JWT temporary key mechanism. A POST request to `https://mp.speechmatics.com/v1/api_keys?type={batch|rt}` with the long-lived API key as Bearer token and a JSON body containing `ttl` (time-to-live in seconds) returns a temporary JWT. This JWT is then used as the Bearer token for subsequent API calls. The JWT has a finite lifetime and must be refreshed before expiry.

The current base `Client` in `client/client.go` implements a fictional OAuth-style flow: it exchanges an API key for an `AuthToken` via a token endpoint, caches it with mutex protection, and auto-refreshes based on a configurable threshold. This entire flow does not correspond to any real Speechmatics API endpoint. The `AuthToken` struct, `AuthError` type, `ensureValidToken` method, and `makeAuthenticatedRequest` helper must all be removed.

- **Decision**: Remove the fictional OAuth flow entirely. Implement a two-mode auth system: (1) direct API key as Bearer token (default), and (2) optional JWT temporary key generation via `mp.speechmatics.com/v1/api_keys` with automatic refresh.
- **Rationale**: The real API uses direct API key auth for simplicity, with JWT as an opt-in security enhancement for production deployments where short-lived credentials are preferred. The current OAuth implementation is non-functional against the real API.
- **Alternatives considered**: (a) Wrapping the API key in a mock OAuth flow for consistency with the existing code -- rejected because it adds complexity with no benefit and misrepresents the API. (b) JWT-only auth -- rejected because the direct API key path is the primary and simplest auth method documented by Speechmatics.

---

## Research Area 2: Speechmatics Batch API

### Findings

The Speechmatics Batch API v2 is a REST API rooted at `https://asr.api.speechmatics.com/v2/jobs`. Regional endpoints follow the pattern `https://{region}.asr.api.speechmatics.com/v2/jobs` where region is one of `eu1`, `us1`, or `au1`.

**Job Submission** (`POST /v2/jobs`): Multipart form data with two parts: `data_file` (the audio binary) and `config` (JSON string). The config JSON uses a nested structure with `type` (always `"transcription"`), `transcription_config` (language, operating_point, diarization, additional_vocab, enable_entities, punctuation_overrides, speaker_diarization_config, channel_diarization_labels, domain, output_locale), and optional feature configs at the top level alongside `transcription_config`.

**Feature Configs** (all top-level siblings of `transcription_config`):

- `sentiment_analysis_config` -- empty object `{}` enables the feature
- `summarization_config` -- `content_type` (informative/conversational/auto), `summary_length` (brief/detailed), `summary_type` (paragraphs/bullets)
- `auto_chapters_config` -- empty object `{}` enables the feature
- `topic_detection_config` -- optional `topics` array for custom topic list
- `translation_config` -- `target_languages` array (up to 5 ISO language codes)
- `audio_events_config` -- `types` array (e.g., `["laughter", "music"]`)
- `audio_filtering_config` -- filters audio events from transcript
- `transcript_filtering_config` -- removes profanity/disfluencies
- `language_identification_config` -- `expected_languages` array for auto language detection

**Remote Audio**: Instead of uploading `data_file`, the config can include `fetch_data` with a `url` field pointing to a remote audio file. When `fetch_data` is present, the `data_file` multipart part is omitted.

**Notifications**: `notification_config` is an array of webhook objects, each with `url`, `contents` (array of result types to include), `method` (default `post`), and optional `auth_headers`.

**Tracking**: The config supports a `tracking` object with `title`, `reference`, and `tags` for metadata.

**Job Management**:
- `GET /v2/jobs` -- list jobs with optional filtering
- `GET /v2/jobs/{id}` -- job status (response nests status under `job.status`)
- `DELETE /v2/jobs/{id}` -- delete job (optional `?force=true` for running jobs)
- `GET /v2/jobs/{id}/transcript` -- retrieve results with `?format=json-v2|txt|srt`

**Transcript Response** (`json-v2` format): Contains `metadata`, `results` (array of word/punctuation/entity items with alternatives, confidence, speaker labels, timing), and optional top-level fields: `sentiment_analysis` (segments + overall summary), `topics` (segments + summary), `chapters` (array with title, start/end times, summary), `summary` (content string), `translations` (keyed by language code), `audio_events` (array with type, timing), `audio_event_summary` (counts by type).

- **Decision**: Implement full coverage of all batch API endpoints and config options with typed structs matching the API JSON exactly. Use multipart form data for submission with separate `data_file` and `config` parts. Support `fetch_data` as an alternative to file upload.
- **Rationale**: The Speechmatics batch API has a well-defined REST interface with consistent patterns. Full coverage ensures the Go client can be used for any batch transcription workflow without falling back to raw HTTP calls. The nested config structure is critical to get right as the current implementation already uses it correctly in `BatchClient`.
- **Alternatives considered**: (a) Partial coverage of only transcription and sentiment -- rejected because the API offers a rich feature set (summarization, chapters, topics, translation) that users expect from a complete client library. (b) Dynamic map-based config instead of typed structs -- rejected because typed structs provide compile-time safety, IDE support, and self-documentation, which are the primary value of a client library over raw HTTP.

---

## Research Area 3: Speechmatics Real-Time WebSocket API

### Findings

The Speechmatics Real-Time API uses WebSocket connections at `wss://{region}.rt.speechmatics.com/v2`. The WebSocket path is `/v2`, not `/v2/realtime` as used in the current implementation. Regional prefixes are `eu1`, `us1`, `au1` (same regions as batch). Authentication is via the `Authorization: Bearer <api_key>` header on the WebSocket upgrade request.

**Client-to-Server Messages**:

- `StartRecognition` -- JSON message sent immediately after connection. Contains `message` field set to `"StartRecognition"`, `audio_format` (required: `type` as `"raw"` or `"file"`, and for raw: `encoding` as `"pcm_s16le"`, `"pcm_f32le"`, or `"mulaw"`, plus `sample_rate`), and `transcription_config` (language, operating_point, enable_partials, enable_entities, max_delay, max_delay_mode, diarization, speaker_diarization_config, additional_vocab, punctuation_overrides, conversation_config, audio_filtering_config, transcript_filtering_config, translation_config, audio_events_config, channel_diarization_labels).
- `AddAudio` -- Binary WebSocket frame containing raw audio bytes. Not JSON-wrapped. The current implementation incorrectly wraps audio in a JSON message; this must be changed to send binary frames directly.
- `EndOfStream` -- JSON message with `message` set to `"EndOfStream"` and `last_seq_no` indicating the sequence number of the last audio chunk sent. The current implementation uses a nonexistent `StopRecognition` message type which must be replaced.
- `ForceEndOfUtterance` -- JSON message that forces the server to finalize the current utterance and emit an `AddTranscript`.
- `SetRecognitionConfig` -- JSON message to reconfigure transcription mid-session. Only certain fields can be changed (e.g., `additional_vocab`, `max_delay`).

**Server-to-Client Messages**:

- `RecognitionStarted` -- Confirms session start, includes session `id` and `language_pack_info`.
- `AudioAdded` -- Acknowledgement with `seq_no` for tracking which audio has been received.
- `AddTranscript` -- Final transcript for a completed utterance. Contains `results` array (same structure as batch: alternatives with content, confidence, language, speaker label), `metadata` (start_time, end_time, transcript), and optional `translations`.
- `AddPartialTranscript` -- Partial (interim) transcript that may change. Same structure as `AddTranscript`.
- `AddTranslation` -- Final translation for a completed utterance.
- `AddPartialTranslation` -- Partial translation that may change.
- `EndOfUtterance` -- Marks the boundary between utterances.
- `EndOfTranscript` -- Sent after the server finishes processing all audio following `EndOfStream`. The client must wait for this before closing the connection.
- `AudioEventStarted` / `AudioEventEnded` -- Audio event detection boundaries (laughter, music, etc.).
- `Info` -- Informational messages from the server (e.g., model loading progress).
- `Warning` -- Non-fatal warnings (e.g., audio quality issues).
- `Error` -- Fatal errors that typically precede connection close.

**Audio Sequence Tracking**: The client must maintain a sequence counter incremented with each `AddAudio` binary frame sent. The `AudioAdded` message from the server contains the corresponding `seq_no`. The final `EndOfStream` message must include `last_seq_no` set to the total number of audio chunks sent.

- **Decision**: Rewrite the real-time client to use the correct WebSocket path (`/v2`), send audio as binary frames, use proper message types (`EndOfStream` with `last_seq_no` instead of `StopRecognition`), and implement typed handlers for all server message types via a callback-based dispatch system.
- **Rationale**: The current real-time implementation has fundamental protocol errors that make it non-functional against the real Speechmatics API. The correct protocol uses binary frames for audio (efficiency), JSON text frames for control messages (structured), and a well-defined message lifecycle (StartRecognition -> AddAudio* -> EndOfStream -> wait for EndOfTranscript).
- **Alternatives considered**: (a) Patching the existing implementation to fix only the critical errors -- rejected because the message type system, audio handling, and connection lifecycle all need changes, leaving very little of the original code intact. (b) Using a channel-based message system instead of callbacks -- rejected because callbacks match the pattern used by the official Speechmatics Python and JavaScript SDKs, making the Go client familiar to developers who have used those SDKs. Channels can be layered on top by callers if preferred.

---

## Research Area 4: Go Client Architecture

### Findings

The official Speechmatics SDKs (Python `speechmatics-python` and JavaScript `speechmatics-js`) use a pattern where batch and real-time clients share common configuration and authentication but have separate client classes with transport-specific logic. The Python SDK has a `BatchClient` and `WebsocketClient` that both accept a `ConnectionSettings` object. The JavaScript SDK follows a similar pattern.

The current Go codebase has three overlapping implementations:
1. Base `Client` (`client.go`) with OAuth-style auth that does not exist in the real API
2. `BatchClient` (`batch.go`) that ignores the base `Client` and passes API key directly as Bearer token
3. `RealTimeClient` (`realtime.go`) that also ignores the base `Client` and manages its own connection

The rewrite architecture extracts shared concerns into a base layer:
- **Auth interface**: Defines `GetToken(ctx context.Context) (string, error)` allowing pluggable auth strategies
- **APIKeyAuth**: Simple implementation that returns the API key directly
- **JWTAuth**: Implementation that calls `mp.speechmatics.com/v1/api_keys` to generate temporary keys, caches them, and refreshes before expiry
- **Base config**: `ConnectionSettings` holds batch URL, realtime URL, API key (with env var fallback), and auth strategy selection
- **BatchClient**: Constructed with `ConnectionSettings`, uses the auth interface for HTTP requests
- **RealTimeClient**: Constructed with `ConnectionSettings`, uses the auth interface for WebSocket upgrade headers

This architecture ensures that switching between API key auth and JWT auth requires only a configuration change, not a code change. Both clients resolve their auth tokens through the same interface.

- **Decision**: Implement a shared auth/config base layer with an `Auth` interface, used by both `BatchClient` and `RealTimeClient`. Extract auth to `client/auth.go`, errors to `client/errors.go`. Remove the old base `Client` entirely.
- **Rationale**: Follows the pattern established by the official Speechmatics SDKs. Avoids code duplication for auth logic. The interface pattern allows testing with mock auth and future auth strategies without modifying client code. Clean separation of concerns: auth knows about tokens, batch knows about HTTP/multipart, realtime knows about WebSocket/binary frames.
- **Alternatives considered**: (a) Fully independent clients with no shared code -- rejected because auth logic (especially JWT refresh) would be duplicated, and configuration would diverge between batch and realtime. (b) Single unified client with both batch and realtime methods -- rejected because the two transports have fundamentally different lifecycles (request/response vs. persistent connection) and combining them into one struct creates an unwieldy API surface. (c) Embedding a base struct instead of using an interface for auth -- rejected because an interface allows cleaner testing (mock auth) and future extensibility (e.g., custom auth providers).

---

## Summary of Key Corrections from Current Implementation

| Area | Current (Broken) | Correct |
|------|-------------------|---------|
| Auth | OAuth token exchange via `/v1/auth/token` | Direct API key as Bearer token; optional JWT via `/v1/api_keys` |
| Auth header | `makeAuthenticatedRequest` with token refresh | `Authorization: Bearer <api_key>` directly |
| WebSocket path | `/v2/realtime` | `/v2` |
| Audio sending | JSON-wrapped audio data | Binary WebSocket frames |
| End session | `StopRecognition` message | `EndOfStream` with `last_seq_no` |
| Batch API path | `/jobs` | `/v2/jobs` |
| Config features | Language, diarization, sentiment only | Full feature set: summarization, chapters, topics, translation, audio events, filtering, notifications |
| Response types | Basic transcript results | Full typed structs: sentiment, topics, chapters, summary, translations, audio events |
| RT message types | Limited subset | All 13 server message types with typed handlers |
