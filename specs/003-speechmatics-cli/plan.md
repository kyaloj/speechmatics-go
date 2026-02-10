# Implementation Plan: Speechmatics CLI

**Branch**: `003-speechmatics-cli` | **Date**: 2025-02-09 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/003-speechmatics-cli/spec.md`

## Summary

Build a CLI tool (`cmd/speechmatics/`) that wraps the existing `client/` and `models/` packages to provide full command-line access to the Speechmatics speech-to-text API. The CLI uses Cobra for command/flag management and `gopkg.in/yaml.v3` for config file parsing. It exposes batch transcription (submit, poll, retrieve, list, delete), real-time transcription (WebSocket streaming with callbacks), feature discovery, and configurable auth (API key or JWT). Output supports human-readable text, JSON, and quiet modes with terminal detection.

## Technical Context

**Language/Version**: Go 1.24+
**Primary Dependencies**: `github.com/spf13/cobra` (CLI framework), `gopkg.in/yaml.v3` (config parsing), existing `github.com/gorilla/websocket`
**Storage**: N/A (CLI tool, no persistence beyond config file)
**Testing**: `go test` with table-driven tests, mock clients via interfaces, `os/exec` for integration tests
**Target Platform**: Linux, macOS, Windows (single binary)
**Project Type**: Single project (Go CLI binary + existing library)
**Performance Goals**: N/A (thin CLI wrapper; performance bounded by API and network)
**Constraints**: Minimal new dependencies; thread-safe real-time streaming; graceful signal handling
**Scale/Scope**: ~8 Go source files in `cmd/speechmatics/`, ~1500 LOC estimated

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. API Fidelity | PASS | CLI flags map directly to library types which already match API JSON exactly |
| II. Test-First Development | PASS | TDD with mock client interfaces; >= 80% coverage target |
| III. Integration Testing | PASS | CLI integration tests verify command output, exit codes, flag parsing |
| IV. Documentation First | PASS | Godoc on all exports; quickstart.md; README updated; CLAUDE.md updated |
| V. Quality Standards | PASS | Error wrapping; input validation; resource cleanup; `go vet` clean |
| VI. Concurrency Safety | PASS | Signal handling with context cancellation; real-time streaming goroutines managed |
| VII. Idiomatic Go | PASS | Cobra conventions; `context.Context` threading; error returns; `cmd/` layout |

No violations. Gate passes.

## Project Structure

### Documentation (this feature)

```text
specs/003-speechmatics-cli/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── cli-commands.md  # Full command/flag contract
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
cmd/speechmatics/
├── main.go              # Entry point, root command, version
├── config.go            # YAML config loading, flag/env/config merging
├── config_test.go       # Config loading and precedence tests
├── batch.go             # batch command group + submit/status/transcript/list/delete
├── batch_test.go        # Batch command tests with mock client
├── realtime.go          # rt transcribe command with streaming and callbacks
├── realtime_test.go     # Real-time command tests with mock client
├── features.go          # features command
├── features_test.go     # Features command tests
├── output.go            # Output formatting (text, JSON, quiet, terminal detection)
└── output_test.go       # Output formatting tests
```

**Structure Decision**: Single `cmd/speechmatics/` package following Go convention for CLI binaries. All CLI logic lives here as `package main`. The CLI imports `client/` and `models/` as library dependencies — no changes to those packages.

## Complexity Tracking

No constitution violations to justify.
