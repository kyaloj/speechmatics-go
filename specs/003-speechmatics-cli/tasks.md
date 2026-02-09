# Tasks: Speechmatics CLI

**Input**: Design documents from `/specs/003-speechmatics-cli/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: TDD approach — constitution mandates test-first development with >= 80% coverage.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization, dependencies, and CLI skeleton

- [X] T001 Create `cmd/speechmatics/` directory and initialize Cobra root command with global flags (--api-key, --batch-url, --rt-url, --auth-mode, --jwt-ttl, --jwt-type, --config, --output, --quiet, --verbose) and version subcommand in `cmd/speechmatics/main.go`
- [X] T002 Add `github.com/spf13/cobra` and `gopkg.in/yaml.v3` dependencies via `go get`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Config loading, output formatting, and auth resolution that ALL commands depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] Implement YAML config file loading and flag/env/config precedence merging in `cmd/speechmatics/config.go` — Config struct with yaml tags, `loadConfig()` reads from `~/.speechmatics/config.yaml` or `--config` path, `resolveValue()` implements flag > env > config > default precedence
- [X] T004 [P] Implement config tests in `cmd/speechmatics/config_test.go` — test precedence (flag > env > config > default), missing config file graceful handling, invalid YAML error, custom config path, all config fields
- [X] T005 [P] Implement output formatting helpers in `cmd/speechmatics/output.go` — `isTerminal()` detection via `os.Stdout.Stat()`, `printJSON()` for `--output json`, `printTable()` for human-readable tables, `printQuiet()` for `--quiet` mode, `printVerbose()` for `--verbose` debug output to stderr
- [X] T006 [P] Implement output tests in `cmd/speechmatics/output_test.go` — test JSON output, table formatting, quiet mode suppression, verbose stderr output, non-terminal detection
- [X] T007 Implement auth resolution helper in `cmd/speechmatics/config.go` — `resolveAuth()` creates `client.APIKeyAuth` or `client.JWTAuth` based on `--auth-mode` flag, wires `ConnectionSettings` with resolved values

**Checkpoint**: Foundation ready — config loads, output formats, auth resolves. User story implementation can begin.

---

## Phase 3: User Story 1 — Batch Transcription from Local Audio File (Priority: P1) 🎯 MVP

**Goal**: Users can submit a local audio file for batch transcription, poll for completion, and retrieve results in JSON/text/SRT format — all via a single `--wait` command or separate submit/transcript commands.

**Independent Test**: Run `speechmatics batch submit --audio-file test.wav --language en --wait` against a mock server and verify multipart upload, polling, and formatted transcript output.

### Tests for User Story 1

- [X] T008 [P] [US1] Write batch command tests in `cmd/speechmatics/batch_test.go` — test `batch submit` flag parsing (audio-file, language, all intelligence flags), config building (flag-to-BatchJobConfig mapping including --sentiment → &SentimentAnalysisConfig{}, --translate → TranslationConfig), submit with --wait (poll + retrieve), --format flag (json/text/srt), --quiet output (job ID only), --timeout and --poll-interval, input validation (missing file, missing language), API error handling (401, 429)

### Implementation for User Story 1

- [X] T009 [US1] Implement `batch` command group and `batch submit` subcommand in `cmd/speechmatics/batch.go` — define all flags per contracts/cli-commands.md, implement `buildBatchJobConfig()` to translate flags into `models.BatchJobConfig`, implement `runBatchSubmit()` that opens audio file, calls `BatchClient.SubmitJob()`, optionally polls with `--wait` (default 5s interval, 30m timeout), retrieves transcript in requested format, handles SIGINT during polling
- [X] T010 [US1] Implement `batch status` and `batch transcript` subcommands in `cmd/speechmatics/batch.go` — `batch status --job-id` calls `GetJobStatus()` and formats output, `batch transcript --job-id --format` calls appropriate method (GetTranscriptionResult/GetTranscriptionText/GetTranscriptionSRT)

**Checkpoint**: `speechmatics batch submit --audio-file test.wav --language en --wait` works end-to-end. User Story 1 fully functional.

---

## Phase 4: User Story 2 — Real-Time Transcription from Audio Stream (Priority: P1)

**Goal**: Users can stream audio from a file or stdin for real-time transcription with incremental output, partial transcript display, and graceful shutdown.

**Independent Test**: Pipe audio data to `speechmatics rt transcribe --language en --encoding pcm_s16le --sample-rate 16000` and verify WebSocket connection, binary streaming, and transcript output.

### Tests for User Story 2

- [X] T011 [P] [US2] Write real-time command tests in `cmd/speechmatics/realtime_test.go` — test flag parsing (audio-file, encoding, sample-rate, language, partials, translate, chunk-size), config building (flags → AudioFormat + RTTranscriptionConfig), stdin detection when no --audio-file, callback wiring (OnTranscript, OnPartialTranscript, OnTranslation, OnError), partial display with \r carriage return, graceful SIGINT handling (EndOfStream + 5s wait), EOF handling

### Implementation for User Story 2

- [X] T012 [US2] Implement `rt` command group and `rt transcribe` subcommand in `cmd/speechmatics/realtime.go` — define all flags per contracts, implement `buildAudioFormat()` and `buildRTConfig()`, implement `runRTTranscribe()` that: resolves audio source (file or stdin), creates RealTimeClient, registers callbacks (OnTranscript prints new line, OnPartialTranscript overwrites with \r, OnTranslation prints with language prefix, OnError/OnWarning/OnInfo to stderr), calls Connect + StartRecognition, streams audio in configurable chunk-size, sends EndOfStream on EOF, waits for EndOfTranscript with context, handles SIGINT with 5s graceful shutdown timeout

**Checkpoint**: `speechmatics rt transcribe --audio-file audio.raw --language en --encoding pcm_s16le --sample-rate 16000` works end-to-end.

---

## Phase 5: User Story 3 — Job Management (Priority: P2)

**Goal**: Users can list, inspect, and delete batch jobs for operational management.

**Independent Test**: Run `speechmatics batch list`, `batch status --job-id`, `batch delete --job-id` and verify output formatting.

### Implementation for User Story 3

- [X] T013 [US3] Implement `batch list` and `batch delete` subcommands in `cmd/speechmatics/batch.go` — `batch list --limit --created-before` calls ListJobs() and formats as table (ID, status, data name, created, duration) or JSON, `batch delete --job-id --force` calls DeleteJob() and prints confirmation
- [X] T014 [US3] Add batch list/delete tests in `cmd/speechmatics/batch_test.go` — test list with limit and created-before params, list table and JSON output, delete confirmation, force delete, error handling

**Checkpoint**: All batch management commands work. Users can list, inspect, and delete jobs.

---

## Phase 6: User Story 4 — Batch Transcription from Remote URL (Priority: P2)

**Goal**: Users can submit batch jobs with remote audio URLs instead of file uploads.

**Independent Test**: Run `speechmatics batch submit --audio-url https://example.com/audio.wav --language en` and verify fetch_data config.

### Implementation for User Story 4

- [X] T015 [US4] Add `--audio-url` and `--fetch-auth-header` support to `batch submit` in `cmd/speechmatics/batch.go` — when --audio-url is set, populate `FetchData` on BatchJobConfig and call `SubmitJobFromURL()` instead of `SubmitJob()`, validate mutual exclusivity with --audio-file
- [X] T016 [US4] Add remote URL submit tests in `cmd/speechmatics/batch_test.go` — test --audio-url sets FetchData, --fetch-auth-header included, mutual exclusion with --audio-file, --wait works with URL submit

**Checkpoint**: `speechmatics batch submit --audio-url <url> --language en --wait` works.

---

## Phase 7: User Story 5 — Feature Discovery (Priority: P3)

**Goal**: Users can discover available languages, features, and translation pairs.

**Independent Test**: Run `speechmatics features` and verify formatted output of languages and capabilities.

### Tests for User Story 5

- [X] T017 [P] [US5] Write features command tests in `cmd/speechmatics/features_test.go` — test features list output (text table and JSON), --language filter, error handling

### Implementation for User Story 5

- [X] T018 [US5] Implement `features` command in `cmd/speechmatics/features.go` — calls `BatchClient.GetFeatures()`, formats as table (language, diarization modes, features, translation pairs) or JSON, supports --language filter

**Checkpoint**: `speechmatics features` displays available capabilities.

---

## Phase 8: User Story 6 — Configuration via Config File (Priority: P3)

**Goal**: Users can store persistent settings in `~/.speechmatics/config.yaml`.

**Independent Test**: Create a config file, run any command without flags, verify config values are used.

### Implementation for User Story 6

- [X] T019 [US6] Add config file integration tests in `cmd/speechmatics/config_test.go` — test that config file values are used when flags are absent, flag overrides config, env var overrides config but not flag, custom --config path works, config file with all fields

**Checkpoint**: Config file fully integrated with all commands.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, quality gates, and final validation

- [X] T020 [P] Update README.md with CLI installation (`go install`), usage examples from quickstart.md, command reference
- [X] T021 [P] Update CLAUDE.md with CLI architecture (cmd/speechmatics/ layout, cobra commands, config precedence)
- [X] T022 Run quality gate: `go vet ./...`, `go test -race ./...`, `go test -cover ./...` (>= 80%), verify no TODOs/FIXMEs, all exported symbols have Godoc comments
- [X] T023 Run quickstart.md validation: verify all example commands in quickstart.md compile and parse correctly (flag validation, not live API calls)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 — BLOCKS all user stories
- **US1 Batch (Phase 3)**: Depends on Phase 2
- **US2 Real-Time (Phase 4)**: Depends on Phase 2 — can run in parallel with Phase 3
- **US3 Job Mgmt (Phase 5)**: Depends on Phase 3 (extends batch.go)
- **US4 Remote URL (Phase 6)**: Depends on Phase 3 (extends batch.go)
- **US5 Features (Phase 7)**: Depends on Phase 2 — can run in parallel with Phases 3-6
- **US6 Config File (Phase 8)**: Depends on Phase 2 — mostly a test/validation phase
- **Polish (Phase 9)**: Depends on all user stories complete

### User Story Dependencies

- **US1 (Batch)**: After Phase 2 — no other story dependencies
- **US2 (Real-Time)**: After Phase 2 — independent of US1
- **US3 (Job Mgmt)**: After US1 — extends batch.go with list/delete
- **US4 (Remote URL)**: After US1 — extends batch submit with --audio-url
- **US5 (Features)**: After Phase 2 — fully independent
- **US6 (Config File)**: After Phase 2 — config already built in Phase 2, this adds integration tests

### Parallel Opportunities

- T003, T004, T005, T006 can all run in parallel (different files)
- T008 and T011 can run in parallel (different test files)
- US1 and US2 can run in parallel after Phase 2 (different files: batch.go vs realtime.go)
- US5 can run in parallel with any user story (separate file: features.go)
- T020 and T021 can run in parallel (different files)

---

## Parallel Example: Phase 2 Foundation

```bash
# Launch all foundational tasks together:
Task: "Implement config loading in cmd/speechmatics/config.go"
Task: "Implement config tests in cmd/speechmatics/config_test.go"
Task: "Implement output formatting in cmd/speechmatics/output.go"
Task: "Implement output tests in cmd/speechmatics/output_test.go"
```

## Parallel Example: User Stories 1 + 2

```bash
# After Phase 2, launch both P1 stories:
Task: "Implement batch commands in cmd/speechmatics/batch.go"
Task: "Implement rt transcribe in cmd/speechmatics/realtime.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001-T002)
2. Complete Phase 2: Foundational (T003-T007)
3. Complete Phase 3: User Story 1 — Batch (T008-T010)
4. **STOP and VALIDATE**: `speechmatics batch submit --audio-file test.wav --language en --wait`
5. Deploy/demo the MVP

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add US1 (Batch) → Test independently → MVP!
3. Add US2 (Real-Time) → Test independently → Core complete
4. Add US3 (Job Mgmt) + US4 (Remote URL) → Batch fully featured
5. Add US5 (Features) + US6 (Config) → Full feature set
6. Polish → Production ready

---

## Summary

| Phase | Tasks | Priority |
|-------|-------|----------|
| 1: Setup | T001-T002 | P0 |
| 2: Foundational | T003-T007 | P0 |
| 3: US1 Batch | T008-T010 | P1 |
| 4: US2 Real-Time | T011-T012 | P1 |
| 5: US3 Job Mgmt | T013-T014 | P2 |
| 6: US4 Remote URL | T015-T016 | P2 |
| 7: US5 Features | T017-T018 | P3 |
| 8: US6 Config File | T019 | P3 |
| 9: Polish | T020-T023 | P1 |
| **Total** | **23 tasks** | |
