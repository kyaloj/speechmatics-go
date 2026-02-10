# Research: Speechmatics CLI

**Feature**: 003-speechmatics-cli | **Date**: 2025-02-09

## CLI Framework

**Decision**: `cobra` (command framework) + `gopkg.in/yaml.v3` (config file parsing), without Viper

**Rationale**: Cobra provides excellent nested subcommand support, auto-generated help, and shell completions — all required for this CLI with 8+ subcommands and 20+ flags. However, Viper's transitive dependency tree is too heavy for a project that currently has only 1 external dependency (`gorilla/websocket`). Instead, we'll use Cobra for command/flag management and implement simple YAML config loading with `gopkg.in/yaml.v3` directly. The config merging logic (flag > env > config file) is straightforward enough to implement in ~50 lines without a full config framework.

**Alternatives considered**:
- `cobra` + `viper`: Excellent features but Viper's dependency bloat (dozens of transitive deps for config format support, remote stores) is disproportionate for a simple YAML config file.
- `urfave/cli/v3`: Lighter weight but smaller ecosystem, less battle-tested for complex CLIs, and v3 is relatively new (Jan 2026).
- Go stdlib `flag`: Eliminated — no nested subcommand support, no help generation, no config merging. Would require building a custom framework.

## YAML Library

**Decision**: `gopkg.in/yaml.v3`

**Rationale**: Standard Go YAML library, lightweight, well-tested. The CLI config file is YAML-only (no JSON interop needed), so `sigs.k8s.io/yaml` (which converts YAML→JSON first) adds unnecessary Kubernetes ecosystem weight.

**Alternatives considered**:
- `sigs.k8s.io/yaml`: Useful when you need dual YAML+JSON struct tags, but our models already use `json` tags for API communication — config file tags are separate.

## Config File Strategy

**Decision**: Simple YAML struct loaded at startup, merged with env vars and flags in a single `resolveConfig()` function

**Rationale**: The config file stores a small, well-known set of fields (API key, URLs, default language, auth mode). A full config framework (Viper, koanf) is unnecessary. Precedence: explicit flag > environment variable > config file > built-in default.

**Config file location**: `~/.speechmatics/config.yaml` (XDG not required — single platform-agnostic path)

## Output Formatting

**Decision**: Structured formatters with terminal detection

**Rationale**: The CLI needs three output modes: human-friendly (default when stdout is a terminal), JSON (`--output json`), and quiet (`--quiet`). Terminal detection via `os.Stdout.Stat()` determines whether to use ANSI formatting and progress indicators. Real-time partial transcripts use `\r` carriage return for in-place updates.

## New Dependencies Summary

| Package | Purpose | Weight |
|---------|---------|--------|
| `github.com/spf13/cobra` | CLI framework (commands, flags, help, completions) | Moderate (pulls pflag) |
| `gopkg.in/yaml.v3` | YAML config file parsing | Light |

Total new deps: 2 direct (cobra brings pflag as transitive). Project goes from 1 to 3 direct deps.
