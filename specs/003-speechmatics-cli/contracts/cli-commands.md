# CLI Command Contracts: Speechmatics CLI

**Feature**: 003-speechmatics-cli | **Date**: 2025-02-09

## Command Structure

```
speechmatics [global-flags] <command> [sub-command] [command-flags]
```

## Global Flags

| Flag | Type | Env Var | Config Key | Default | Description |
|------|------|---------|------------|---------|-------------|
| `--api-key` | string | `SPEECHMATICS_API_KEY` | `api_key` | (required) | API key |
| `--batch-url` | string | `SPEECHMATICS_BATCH_URL` | `batch_url` | `https://asr.api.speechmatics.com/v2` | Batch API URL |
| `--rt-url` | string | `SPEECHMATICS_RT_URL` | `realtime_url` | `wss://eu2.rt.speechmatics.com/v2` | Real-time URL |
| `--auth-mode` | string | — | `auth_mode` | `apikey` | Auth mode: `apikey` or `jwt` |
| `--jwt-ttl` | int | — | `jwt_ttl` | `60` | JWT TTL in seconds |
| `--jwt-type` | string | — | — | (auto) | JWT type: `batch` or `rt` |
| `--config` | string | — | — | `~/.speechmatics/config.yaml` | Config file path |
| `--output` | string | — | `output` | `text` | Output format: `text` or `json` |
| `--quiet` | bool | — | — | `false` | Suppress non-essential output |
| `--verbose` | bool | — | — | `false` | Show debug details |

## Commands

### `batch submit`

Submit a batch transcription job.

**Flags**:

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--audio-file` | string | * | — | Local audio file path |
| `--audio-url` | string | * | — | Remote audio URL (mutually exclusive with `--audio-file`) |
| `--language` | string | yes | — | Language code (BCP-47) |
| `--wait` | bool | no | false | Poll until complete, print transcript |
| `--format` | string | no | `json` | Output format when `--wait`: `json`, `text`, `srt` |
| `--poll-interval` | duration | no | `5s` | Poll interval for `--wait` |
| `--timeout` | duration | no | `30m` | Max wait time for `--wait` |
| `--operating-point` | string | no | — | `standard` or `enhanced` |
| `--diarization` | string | no | — | `speaker` or `channel` |
| `--domain` | string | no | — | Specialized model domain |
| `--output-locale` | string | no | — | Output formatting locale |
| `--additional-vocab` | []string | no | — | Custom vocabulary (repeatable) |
| `--enable-entities` | bool | no | false | Enable entity recognition |
| `--sentiment` | bool | no | false | Enable sentiment analysis |
| `--summarize` | bool | no | false | Enable summarization |
| `--summary-type` | string | no | — | Summary type |
| `--summary-length` | string | no | — | Summary length |
| `--summary-content-type` | string | no | — | Summary content type |
| `--chapters` | bool | no | false | Enable auto chapters |
| `--topics` | bool | no | false | Enable topic detection |
| `--topic-list` | []string | no | — | Custom topic bias list |
| `--translate` | []string | no | — | Target languages for translation |
| `--audio-events` | bool | no | false | Enable audio event detection |
| `--audio-event-types` | []string | no | — | Audio event type filter |
| `--notification-url` | string | no | — | Webhook notification URL |
| `--tracking-title` | string | no | — | Job tracking title |
| `--tracking-reference` | string | no | — | Job tracking reference |
| `--tracking-tags` | []string | no | — | Job tracking tags |
| `--fetch-auth-header` | []string | no | — | Auth headers for remote URL fetch |

**Exit codes**: 0 success, 1 API error, 2 input validation error

**stdout** (quiet mode): job ID only
**stdout** (normal): "Job submitted: {id}" or full transcript with `--wait`
**stderr**: progress/status messages

### `batch status`

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--job-id` | string | yes | Job ID |

**stdout** (text): Status table (ID, status, data name, created, duration)
**stdout** (json): Full JobInfo JSON

### `batch transcript`

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--job-id` | string | yes | — | Job ID |
| `--format` | string | no | `json` | `json`, `text`, or `srt` |

**stdout**: Transcript in requested format

### `batch list`

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--limit` | int | no | 0 (all) | Max jobs to return |
| `--created-before` | string | no | — | ISO 8601 timestamp filter |

**stdout** (text): Table of jobs
**stdout** (json): JSON array of JobInfo

### `batch delete`

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--job-id` | string | yes | — | Job ID |
| `--force` | bool | no | false | Force-cancel running jobs |

**stdout**: "Job {id} deleted" or "Job {id} force-deleted"

### `rt transcribe`

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--audio-file` | string | * | — | Audio file path (or stdin if omitted) |
| `--language` | string | yes | — | Language code |
| `--encoding` | string | yes** | — | Audio encoding (e.g., `pcm_s16le`) |
| `--sample-rate` | int | yes** | — | Sample rate in Hz |
| `--audio-type` | string | no | `raw` | `raw` or `file` |
| `--chunk-size` | int | no | 8192 | Bytes per audio chunk |
| `--partials` | bool | no | false | Show partial transcripts |
| `--operating-point` | string | no | — | `standard` or `enhanced` |
| `--diarization` | string | no | — | `speaker` or `channel` |
| `--max-delay` | float | no | — | Max seconds before producing result |
| `--max-delay-mode` | string | no | — | `fixed` or `flexible` |
| `--translate` | []string | no | — | Target languages |
| `--audio-events` | bool | no | false | Enable audio events |
| `--audio-event-types` | []string | no | — | Audio event type filter |
| `--enable-entities` | bool | no | false | Enable entity recognition |

** Required when `--audio-type` is `raw`

**stdout**: Transcript lines as they arrive (partials on same line with `\r`)
**stderr**: Session info, warnings, errors

### `features`

| Flag | Type | Required | Default | Description |
|------|------|----------|---------|-------------|
| `--language` | string | no | — | Filter by language code |

**stdout** (text): Formatted table of languages and features
**stdout** (json): Raw DiscoveryFeatures JSON

### `version`

No flags. Prints version string to stdout.
