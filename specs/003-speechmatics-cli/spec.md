# Feature Specification: Speechmatics CLI

**Feature Branch**: `003-speechmatics-cli`
**Created**: 2025-02-09
**Status**: Draft
**Input**: User description: "Create a CLI that implements everything in the Speechmatics Go client library"

## Clarifications

### Session 2025-02-09

- Q: How should partial transcripts be displayed in the terminal when `--partials` is enabled? → A: In-place update — partials overwrite the current line using carriage return (`\r`); final transcripts append as new lines.
- Q: What is the maximum wait time for EndOfTranscript after Ctrl+C before force-closing? → A: 5 seconds.
- Q: What is the default timeout for `--wait` batch polling? → A: 30 minutes, overridable with `--timeout`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Batch Transcription from Local Audio File (Priority: P1)

A developer or operations engineer uses the CLI to submit a local audio file for batch transcription, wait for results, and retrieve the transcript in their preferred format. This is the most common use case — a single command that handles the full submit-poll-retrieve workflow.

**Why this priority**: Batch transcription of local audio files is the primary use case for most users. A single "submit and wait" command provides immediate, end-to-end value without requiring users to manage job lifecycle manually.

**Independent Test**: Can be fully tested by running the CLI with a test audio file against a mock HTTP server, verifying that the correct API calls are made (multipart upload, polling, transcript retrieval) and that the output is formatted correctly.

**Acceptance Scenarios**:

1. **Given** a valid API key in the environment and a local audio file, **When** the user runs `speechmatics batch submit --audio-file recording.wav --language en`, **Then** the CLI uploads the file, prints the job ID, and exits.
2. **Given** a submitted job, **When** the user runs `speechmatics batch transcript --job-id <id>`, **Then** the CLI retrieves and prints the full JSON transcript.
3. **Given** a valid API key and local audio file, **When** the user runs `speechmatics batch submit --audio-file recording.wav --language en --wait`, **Then** the CLI submits the job, polls until completion, retrieves the transcript, and prints it — all in one command.
4. **Given** a completed job, **When** the user requests `--format text` or `--format srt`, **Then** the CLI prints the transcript as plain text or SRT subtitles respectively.
5. **Given** a batch submission with intelligence features enabled (e.g., `--sentiment`, `--summarize`, `--topics`, `--chapters`), **When** the job completes, **Then** the transcript output includes the corresponding enrichment sections.
6. **Given** a batch submission with translation enabled (e.g., `--translate es,de`), **When** the job completes, **Then** the transcript output includes translations in the specified languages.

---

### User Story 2 - Real-Time Transcription from Audio Stream (Priority: P1)

A developer uses the CLI to stream audio from a file or standard input for real-time transcription, seeing transcript results appear as they are produced.

**Why this priority**: Real-time transcription is a core capability of the Speechmatics API and cannot be replicated by batch mode. Many use cases (live captioning, voice interfaces, real-time monitoring) depend on it.

**Independent Test**: Can be fully tested by piping audio data to the CLI and verifying that WebSocket messages are correctly formed and that transcript output appears incrementally.

**Acceptance Scenarios**:

1. **Given** a valid API key and a raw PCM audio file, **When** the user runs `speechmatics rt transcribe --audio-file audio.raw --language en --encoding pcm_s16le --sample-rate 16000`, **Then** the CLI connects via WebSocket, streams audio in chunks, and prints final transcripts as they arrive.
2. **Given** audio piped from another process, **When** the user runs `ffmpeg -i input.mp4 -f s16le -ar 16000 - | speechmatics rt transcribe --language en --encoding pcm_s16le --sample-rate 16000`, **Then** the CLI reads from stdin and streams it for real-time transcription.
3. **Given** the `--partials` flag, **When** partial transcripts arrive from the server, **Then** the CLI overwrites the current line using carriage return (`\r`); when a final transcript arrives, it prints on a new line.
4. **Given** translation is enabled with `--translate es`, **When** translation messages arrive, **Then** the CLI displays translated text alongside or below the original transcript.
5. **Given** an active real-time session, **When** the audio stream ends (EOF on file or stdin), **Then** the CLI sends EndOfStream, waits for EndOfTranscript, and exits cleanly.
6. **Given** a WebSocket error occurs mid-session, **When** the error is received, **Then** the CLI prints the error details to stderr and exits with a non-zero exit code.

---

### User Story 3 - Job Management (Priority: P2)

A developer or operations engineer uses the CLI to list, inspect, and delete batch transcription jobs for operational management.

**Why this priority**: Job management operations (list, status, delete) are supporting workflows that round out the batch experience but are not required for the core transcribe-and-retrieve flow.

**Independent Test**: Can be tested independently by calling list, status, and delete subcommands against a mock server and verifying correct output formatting.

**Acceptance Scenarios**:

1. **Given** existing batch jobs, **When** the user runs `speechmatics batch list`, **Then** the CLI displays a table of jobs showing ID, status, data name, created time, and duration.
2. **Given** a job ID, **When** the user runs `speechmatics batch status --job-id <id>`, **Then** the CLI displays the job's current status and metadata.
3. **Given** a completed or failed job, **When** the user runs `speechmatics batch delete --job-id <id>`, **Then** the CLI deletes the job and confirms deletion.
4. **Given** a running job, **When** the user runs `speechmatics batch delete --job-id <id> --force`, **Then** the CLI force-cancels and deletes the running job.
5. **Given** the `--limit` flag, **When** the user runs `speechmatics batch list --limit 5`, **Then** only the 5 most recent jobs are displayed.

---

### User Story 4 - Batch Transcription from Remote URL (Priority: P2)

A developer submits a batch transcription job where the audio is fetched from a remote URL rather than uploaded directly.

**Why this priority**: Remote URL submission is essential for large files (over 1 GB) and cloud-native workflows where audio is already hosted, but it is a variation of the primary batch flow rather than a new capability.

**Independent Test**: Can be tested by submitting a job with `--audio-url` and verifying the CLI sends a `fetch_data` config instead of a multipart file upload.

**Acceptance Scenarios**:

1. **Given** a valid API key and a remote audio URL, **When** the user runs `speechmatics batch submit --audio-url https://example.com/audio.wav --language en`, **Then** the CLI submits a job with `fetch_data` configuration and no file upload.
2. **Given** a remote URL requiring authentication, **When** the user provides `--fetch-auth-header "Authorization: Bearer token"`, **Then** the CLI includes the auth headers in the `fetch_data` configuration.
3. **Given** `--wait` is used with `--audio-url`, **When** the job completes, **Then** the CLI polls and retrieves results identically to local file submission.

---

### User Story 5 - Feature Discovery (Priority: P3)

A developer queries the Speechmatics API to discover which languages, features, and translation pairs are available.

**Why this priority**: Feature discovery is a convenience operation for exploring API capabilities. It is useful but not required for core transcription workflows.

**Independent Test**: Can be tested by calling the features subcommand and verifying the output lists available languages and their supported features.

**Acceptance Scenarios**:

1. **Given** a valid API key, **When** the user runs `speechmatics features`, **Then** the CLI displays available languages and their features for both batch and real-time modes.
2. **Given** the `--language en` filter, **When** the user runs `speechmatics features --language en`, **Then** only features for English are displayed.
3. **Given** JSON output mode (`--output json`), **When** the user runs `speechmatics features --output json`, **Then** the raw JSON response is printed for machine consumption.

---

### User Story 6 - Configuration via Config File (Priority: P3)

A developer stores commonly used settings in a configuration file to avoid repetitive flag entry.

**Why this priority**: Config files reduce repetitive typing for power users and enable shareable team configurations, but are not necessary for basic functionality since all settings can be passed via flags or environment variables.

**Independent Test**: Can be tested by creating a config file with API key, language, and feature settings, then running the CLI without those flags and verifying the config values are used.

**Acceptance Scenarios**:

1. **Given** a config file at `~/.speechmatics/config.yaml`, **When** the user runs any command without explicit flags, **Then** the CLI reads defaults from the config file.
2. **Given** a config file and explicit flags, **When** both provide the same setting, **Then** the explicit flag takes precedence over the config file value.
3. **Given** a `--config` flag pointing to a custom path, **When** the user runs a command, **Then** the CLI reads from the specified config file instead of the default location.
4. **Given** the `SPEECHMATICS_API_KEY` environment variable and a config file both set the API key, **When** the user runs a command, **Then** the precedence order is: explicit flag > environment variable > config file.

---

### Edge Cases

- What happens when the user submits a batch job but the API key is missing or invalid? The CLI MUST print a clear authentication error and exit with a non-zero code before making any API calls.
- What happens when a real-time session receives an unknown message type? The CLI MUST log it to stderr in verbose mode and continue processing without crashing.
- What happens when the user interrupts a real-time session with Ctrl+C? The CLI MUST send EndOfStream, wait up to 5 seconds for EndOfTranscript, then force-close the connection and exit.
- What happens when a batch poll times out? The CLI MUST provide a `--timeout` option defaulting to 30 minutes and exit with a clear message if the timeout is reached.
- What happens when the API returns a 429 (rate limited) response? The CLI MUST display the rate limit error and suggest retrying later.
- What happens when the user provides an audio file that doesn't exist? The CLI MUST validate the file path before making any API calls and print a clear error.
- What happens when the CLI is used in a pipeline (stdout is not a terminal)? The CLI MUST suppress progress indicators and formatting, outputting only the transcript content.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The CLI MUST provide a `batch submit` command that uploads a local audio file for batch transcription, returning the job ID.
- **FR-002**: The CLI MUST provide a `batch submit --audio-url` option that submits jobs using remote URL fetch instead of file upload.
- **FR-003**: The CLI MUST provide a `batch submit --wait` option that polls for job completion and retrieves results automatically after submission.
- **FR-004**: The CLI MUST provide a `batch status` command that displays the current status of a batch job.
- **FR-005**: The CLI MUST provide a `batch transcript` command that retrieves results in JSON (default), plain text (`--format text`), or SRT (`--format srt`) format.
- **FR-006**: The CLI MUST provide a `batch list` command with optional `--limit` and `--created-before` filters.
- **FR-007**: The CLI MUST provide a `batch delete` command with an optional `--force` flag for canceling running jobs.
- **FR-008**: The CLI MUST provide an `rt transcribe` command that establishes a WebSocket connection, streams audio from a file or stdin, and prints transcripts as they arrive.
- **FR-009**: The CLI MUST support all batch transcription configuration options as flags: `--language`, `--operating-point`, `--diarization`, `--domain`, `--output-locale`, `--additional-vocab`, `--enable-entities`.
- **FR-010**: The CLI MUST support all batch intelligence features as flags: `--sentiment`, `--summarize`, `--chapters`, `--topics`, `--translate`.
- **FR-011**: The CLI MUST support all real-time transcription configuration options as flags: `--language`, `--operating-point`, `--diarization`, `--partials`, `--max-delay`, `--max-delay-mode`, `--encoding`, `--sample-rate`.
- **FR-012**: The CLI MUST authenticate using `--api-key` flag, `SPEECHMATICS_API_KEY` environment variable, or config file (in that precedence order).
- **FR-013**: The CLI MUST support JWT temporary key authentication via `--auth-mode jwt` with `--jwt-ttl` and `--jwt-type` options.
- **FR-014**: The CLI MUST provide a `features` command that displays available languages and capabilities from the discovery endpoint.
- **FR-015**: The CLI MUST support `--output json` for machine-readable output on all commands.
- **FR-016**: The CLI MUST support `--quiet` mode that suppresses progress output and prints only essential results (e.g., job ID on submit, transcript on retrieve).
- **FR-017**: The CLI MUST support `--verbose` mode that prints request/response details for debugging.
- **FR-018**: The CLI MUST handle Ctrl+C (SIGINT) gracefully: for real-time sessions, send EndOfStream and wait up to 5 seconds for EndOfTranscript before force-closing; for batch polling, stop polling and print the current status.
- **FR-019**: The CLI MUST validate inputs (file existence, required flags, flag combinations) before making API calls and print actionable error messages.
- **FR-020**: The CLI MUST support a `--config` flag and default config file location (`~/.speechmatics/config.yaml`) for persistent settings.
- **FR-021**: The CLI MUST display a version string via `speechmatics version` or `--version`.
- **FR-022**: The CLI MUST provide built-in help for all commands and subcommands via `--help`.
- **FR-023**: The CLI MUST exit with code 0 on success and non-zero on failure, with error messages written to stderr.
- **FR-024**: The CLI MUST support configurable batch and real-time API URLs via `--batch-url`, `--rt-url`, or corresponding environment variables (`SPEECHMATICS_BATCH_URL`, `SPEECHMATICS_RT_URL`).
- **FR-025**: The CLI MUST support real-time audio events configuration via `--audio-events` flag with optional `--audio-event-types` filter.
- **FR-026**: The CLI MUST support webhook notification configuration for batch jobs via `--notification-url` flag.
- **FR-027**: The CLI MUST support tracking metadata on batch jobs via `--tracking-title`, `--tracking-reference`, and `--tracking-tags` flags.
- **FR-028**: The CLI MUST detect when stdout is not a terminal (piped/redirected) and suppress progress indicators and ANSI formatting automatically.

### Key Entities

- **Command**: A top-level action the user invokes (batch, rt, features, version). Each command has subcommands and flags.
- **Configuration**: The merged result of flags, environment variables, and config file values that determines CLI behavior for a given invocation.
- **Job**: A batch transcription job with an ID, status, and associated audio/config/results. Managed through submit, status, transcript, list, and delete operations.
- **Session**: A real-time transcription WebSocket session with lifecycle (connect, start, stream, end). Produces incremental transcript output.
- **Transcript Output**: The formatted result of a transcription, rendered as JSON (structured), plain text, or SRT depending on user preference.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can complete a batch transcription workflow (submit file, retrieve transcript) using a single CLI command in under 3 interactive steps.
- **SC-002**: A user can stream real-time audio from a file or pipe and see transcript output within the expected latency of the Speechmatics real-time API.
- **SC-003**: All batch API features (all intelligence configs, translation, URL fetch, job management, output formats) are accessible through CLI flags without requiring users to write code.
- **SC-004**: All real-time API features (partials, translation, audio events, diarization, encoding options) are accessible through CLI flags without requiring users to write code.
- **SC-005**: The CLI produces machine-readable JSON output on all commands when `--output json` is specified, suitable for scripting and pipeline integration.
- **SC-006**: The CLI provides clear, actionable error messages for all failure modes (auth errors, invalid inputs, API errors, network failures) that enable users to self-resolve issues without consulting documentation.
- **SC-007**: The CLI handles interruption (Ctrl+C) cleanly without leaving orphaned connections or corrupted output in all modes.
- **SC-008**: The CLI can be installed as a single binary with no runtime dependencies.

## Assumptions

- The CLI is a standalone binary distributed alongside (or as part of) the `speechmatics-go` module, built from a `cmd/speechmatics/` directory.
- The CLI targets the same platforms as Go supports (Linux, macOS, Windows).
- The CLI uses the existing `client/` and `models/` packages from the speechmatics-go library — it is a thin wrapper that translates CLI flags into library calls.
- Audio format for real-time streaming must be specified by the user (encoding, sample rate) since the CLI does not perform audio format detection or transcoding.
- The default config file format is YAML for human readability.
- The CLI binary name is `speechmatics` (or `speechmatics.exe` on Windows).
- Progress indicators (spinners, progress bars) are nice-to-have and may be deferred; the core requirement is clear status messages during polling.
- The `--wait` convenience flag on batch submit uses a default poll interval of 5 seconds (configurable via `--poll-interval`) and a default timeout of 30 minutes (configurable via `--timeout`).
