# Feature Specification: Speechmatics Go Client Library

**Feature Branch**: `001-speechmatics-go-client`
**Created**: 2026-02-09
**Status**: Draft
**Input**: User description: "Write a spec for the Speechmatics Go client library implementation as-is so we have that memory"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Batch Transcribe Audio Files (Priority: P1)

As a developer building a speech processing application, I need to submit pre-recorded audio files for transcription and retrieve the results, so that I can convert spoken content to text at scale without managing real-time connections.

**Why this priority**: Batch transcription is the most common entry point for developers integrating speech-to-text. It provides the highest value with the simplest integration path -- upload a file, poll for status, get results.

**Independent Test**: Can be fully tested by submitting a sample audio file, polling until completion, and verifying the returned transcript text matches expected output.

**Acceptance Scenarios**:

1. **Given** a developer with a valid API key and an audio file (MP3, WAV, or FLAC), **When** they create a batch client, configure transcription options (language, diarization, sentiment analysis, entity recognition), and submit the file, **Then** the system returns a job ID that can be used to track the transcription.
2. **Given** a submitted batch job ID, **When** the developer polls for job status, **Then** the system returns the current status ("running", "done", or "failed") with relevant metadata.
3. **Given** a completed batch job (status "done"), **When** the developer requests transcription results, **Then** the system returns the full transcript with word-level timing, confidence scores, speaker labels (if diarization enabled), and sentiment analysis (if enabled).

---

### User Story 2 - Real-Time Stream Transcription (Priority: P2)

As a developer building a live communication tool, I need to stream audio data and receive transcription results in real-time, so that I can display live captions or process spoken content as it happens.

**Why this priority**: Real-time transcription enables live use cases (captions, live meeting notes, voice assistants) that batch cannot serve. It is the second most valuable capability but requires more complex integration (WebSocket management, callback handling).

**Independent Test**: Can be fully tested by connecting to the WebSocket endpoint, streaming a known audio sample, and verifying that partial and final transcription results arrive via the callback with expected content.

**Acceptance Scenarios**:

1. **Given** a developer with a valid API key, **When** they create a real-time client, set a transcription callback, and connect, **Then** a WebSocket connection is established to the Speechmatics API.
2. **Given** an active WebSocket connection, **When** the developer starts recognition and sends audio data, **Then** the callback receives transcription messages containing partial results (if enabled) and final results with word content.
3. **Given** an active recognition session, **When** the developer stops recognition and disconnects, **Then** the session ends gracefully and all resources are cleaned up.

---

### User Story 3 - Authenticate Securely with the API (Priority: P1)

As a developer integrating the library, I need the client to handle authentication transparently using my API key, so that I can focus on transcription logic without managing tokens manually.

**Why this priority**: Authentication is foundational -- no other feature works without it. The library must securely exchange API keys for Bearer tokens and manage token lifecycle automatically.

**Independent Test**: Can be fully tested by providing an API key, making an authenticated request, and verifying that the Authorization header contains a valid Bearer token. Token refresh can be tested by simulating near-expiry scenarios.

**Acceptance Scenarios**:

1. **Given** a developer with a valid API key, **When** they create a client (batch or real-time) and make their first API request, **Then** the library automatically exchanges the API key for a Bearer token and includes it in the Authorization header.
2. **Given** a cached Bearer token that is about to expire (within the refresh threshold), **When** the next API request is made, **Then** the library automatically refreshes the token before it expires without interrupting the request.
3. **Given** an invalid or expired API key, **When** the developer attempts to authenticate, **Then** the library returns a descriptive authentication error that can be programmatically inspected.

---

### User Story 4 - Configure Transcription Features (Priority: P2)

As a developer, I need to configure advanced transcription features like speaker diarization, custom vocabulary, entity recognition, and sentiment analysis, so that I can tailor transcription output to my application's needs.

**Why this priority**: Configuration flexibility differentiates a useful library from a basic one. These features are critical for production use cases but depend on the core transcription flow (P1 stories) being in place.

**Independent Test**: Can be tested by submitting a batch job with each configuration option enabled and verifying the output reflects the configured behavior (e.g., speaker labels appear when diarization is enabled, custom vocabulary words are recognized).

**Acceptance Scenarios**:

1. **Given** a batch transcription configuration with diarization set to "speaker", **When** a multi-speaker audio file is submitted, **Then** the transcript results include speaker labels identifying different speakers.
2. **Given** a configuration with custom vocabulary items, **When** audio containing those terms is transcribed, **Then** the custom vocabulary is included in the API request to improve recognition accuracy.
3. **Given** a batch configuration with sentiment analysis enabled, **When** the transcription completes, **Then** the results include per-segment sentiment labels (positive, neutral, negative) and an overall sentiment summary.
4. **Given** a configuration with entity recognition enabled, **When** the transcription completes, **Then** the results include recognized entities with their entity class.

---

### User Story 5 - Use the Library with Comprehensive Examples (Priority: P3)

As a developer new to the library, I need working example code for both batch and real-time transcription, so that I can quickly understand how to integrate the library into my application.

**Why this priority**: Examples accelerate adoption and reduce support burden, but they depend on all other features being implemented and stable first.

**Independent Test**: Can be tested by running each example with a valid API key and audio file and verifying that it executes without errors and produces transcription output.

**Acceptance Scenarios**:

1. **Given** a developer with an API key and an audio file, **When** they run the batch example with command-line flags (audio-file, language, diarize, sentiment, entities), **Then** the example submits the job, polls for completion, and displays the transcript results.
2. **Given** a developer with an API key, **When** they run the real-time example with appropriate audio input, **Then** the example connects, streams audio, displays transcription results via callbacks, and disconnects cleanly.

---

### Edge Cases

- What happens when the API key is empty or invalid? The library should return a clear authentication error, not a generic connection failure.
- What happens when a batch job fails on the server side? The job status should reflect "failed" with error information, and the developer should be able to detect and handle this.
- What happens when the WebSocket connection drops unexpectedly during real-time transcription? The connection state should update to disconnected and resources should be cleaned up.
- What happens when audio data is sent before recognition is started? The library should return an error indicating the session is not active.
- What happens when the Bearer token expires and the refresh also fails? The library should surface the authentication error rather than silently retrying indefinitely.
- What happens when a batch job ID is invalid or doesn't exist? The API response should be handled and surfaced as a clear error.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Library MUST provide a batch transcription client that can submit audio files, poll job status, and retrieve transcription results via the Speechmatics REST API.
- **FR-002**: Library MUST provide a real-time transcription client that connects via WebSocket, streams audio data, and delivers transcription results through a callback mechanism.
- **FR-003**: Library MUST implement OAuth-style Bearer token authentication, automatically exchanging API keys for tokens and refreshing them before expiration.
- **FR-004**: Library MUST support configuring transcription language for both batch and real-time modes.
- **FR-005**: Library MUST support speaker diarization configuration using string-based mode (e.g., "speaker") for batch transcription.
- **FR-006**: Library MUST support custom vocabulary to improve recognition of domain-specific terms, provided as structured items with content fields.
- **FR-007**: Library MUST support named entity recognition that can be toggled on/off in the transcription configuration.
- **FR-008**: Library MUST support sentiment analysis for batch transcription, returning per-segment sentiment with speaker attribution and an overall summary.
- **FR-009**: Library MUST support operating point selection ("standard", "enhanced") to allow accuracy vs. speed trade-off configuration.
- **FR-010**: Library MUST provide partial transcription results in real-time mode when configured, delivering intermediate results as audio is being processed.
- **FR-011**: Library MUST handle audio file upload via multipart form data for batch job submission.
- **FR-012**: Library MUST protect concurrent access to shared state (tokens, WebSocket connections) using appropriate synchronization mechanisms.
- **FR-013**: Library MUST provide a dedicated authentication error type that allows developers to distinguish auth failures from other errors programmatically.
- **FR-014**: Library MUST support configurable token refresh threshold (defaulting to 5 minutes before expiry).
- **FR-015**: Library MUST maintain WebSocket connection health through periodic keepalive messages.
- **FR-016**: Library MUST return transcription results with word-level timing (start time, end time), confidence scores, and content.
- **FR-017**: Library MUST provide working examples for both batch and real-time transcription that demonstrate all major configuration options.
- **FR-018**: Library MUST support environment variable-based API key configuration for secure credential management.

### Key Entities

- **ConnectionSettings**: Encapsulates API connection details -- base URL, API key, optional auth URL, and token refresh threshold. Used by both batch and real-time clients to establish authenticated sessions.
- **AuthToken**: Represents a time-limited Bearer token with expiration tracking. Manages its own validity state and expiration checking.
- **BatchTranscriptionConfig**: Defines a batch transcription job with a job type, nested transcription configuration (language, diarization, vocabulary, entities, operating point), and optional sentiment analysis configuration.
- **RealtimeTranscriptionConfig**: Defines real-time transcription settings including language, partial results, max delay, and custom vocabulary.
- **TranscriptResult**: The complete output of a transcription job, containing format metadata, job information, transcript items, and optional sentiment analysis results.
- **TranscriptItem**: An individual element in the transcript (word or punctuation) with timing, alternatives, confidence scores, entity classification, and speaker attribution.
- **SentimentAnalysis**: Sentiment results containing per-segment sentiment labels and a summary with overall and per-speaker sentiment counts.
- **RealtimeMessage**: A WebSocket message from the real-time API containing message type, metadata, and transcript results.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Developers can submit an audio file and retrieve a complete transcript through the batch client in 5 or fewer lines of application code (excluding imports and configuration).
- **SC-002**: Developers can establish a real-time transcription session, stream audio, and receive results through callbacks in 10 or fewer lines of application code (excluding imports and configuration).
- **SC-003**: Authentication is fully transparent -- developers provide their API key once and never need to manage tokens, with automatic refresh occurring seamlessly.
- **SC-004**: All public methods are safe for concurrent use from multiple goroutines without requiring external synchronization.
- **SC-005**: Library achieves 90% or higher automated test coverage, with tests covering authentication, batch transcription, real-time transcription, and configuration.
- **SC-006**: Both batch and real-time example programs execute successfully when provided a valid API key and audio file, producing visible transcription output.
- **SC-007**: Developers can enable sentiment analysis, speaker diarization, entity recognition, and custom vocabulary through configuration alone -- no code changes beyond setting configuration fields.
- **SC-008**: Library handles all error conditions (invalid credentials, network failures, malformed responses) with specific, actionable error messages rather than generic failures.

### Assumptions

- The Speechmatics API is available at `https://asr.api.speechmatics.com/v2` for batch operations and via WebSocket for real-time operations.
- Authentication follows an OAuth-style flow where API keys are exchanged for time-limited Bearer tokens at a `/auth/token` endpoint.
- The API expects batch job submissions as multipart form data with a JSON configuration part and an audio data part.
- Sentiment analysis is enabled at the API level by including an empty `sentiment_analysis_config` object in the request.
- Speaker diarization uses string-based mode values (e.g., "speaker") rather than boolean flags, following the current Speechmatics API contract.
- The library targets Go 1.24+ and uses `github.com/gorilla/websocket` as its sole external dependency for WebSocket support.
- Audio format support (MP3, WAV, FLAC, etc.) is determined by the Speechmatics API, not by the library itself -- the library transmits audio data without format validation.
