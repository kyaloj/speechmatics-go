# Data Model: Speechmatics CLI

**Feature**: 003-speechmatics-cli | **Date**: 2025-02-09

## Overview

The CLI is a thin wrapper around the existing `client/` and `models/` packages. It introduces no new persistent data types — all domain types come from the library. The CLI adds only:

1. **Config** — YAML configuration file struct for persistent settings
2. **Output** — Formatting layer between library types and terminal output

## CLI-Specific Types

### Config (YAML file at `~/.speechmatics/config.yaml`)

```
Config
├── api_key: string             # Speechmatics API key
├── batch_url: string           # Batch API base URL
├── realtime_url: string        # Real-time WebSocket URL
├── management_platform_url: string  # JWT management platform URL
├── auth_mode: string           # "apikey" (default) or "jwt"
├── jwt_ttl: int                # JWT token TTL in seconds
├── language: string            # Default language code (e.g., "en")
├── operating_point: string     # Default operating point ("standard" or "enhanced")
└── output: string              # Default output format ("text", "json")
```

**Validation rules**:
- `auth_mode` must be "apikey" or "jwt" (default: "apikey")
- `jwt_ttl` must be > 0 when auth_mode is "jwt"
- `language` must be a valid BCP-47 code (validated by API, not CLI)
- `operating_point` must be "standard" or "enhanced" if set
- `output` must be "text" or "json" if set (default: "text")

**Precedence**: explicit CLI flag > environment variable > config file value > built-in default

### Command Tree

```
speechmatics (root)
├── batch
│   ├── submit          # Submit job (file upload or URL fetch)
│   ├── status          # Get job status
│   ├── transcript      # Get job transcript (json/text/srt)
│   ├── list            # List jobs
│   └── delete          # Delete job
├── rt
│   └── transcribe      # Real-time transcription session
├── features            # Feature discovery
└── version             # Print version
```

### Flag-to-Library Mapping

The CLI translates flags into library types. Key mappings:

**Batch Submit flags → `models.BatchJobConfig`**:
- `--language` → `TranscriptionConfig.Language`
- `--operating-point` → `TranscriptionConfig.OperatingPoint`
- `--diarization` → `TranscriptionConfig.Diarization`
- `--domain` → `TranscriptionConfig.Domain`
- `--output-locale` → `TranscriptionConfig.OutputLocale`
- `--additional-vocab` → `TranscriptionConfig.AdditionalVocab` (parsed: "word" or "word:hint1,hint2")
- `--enable-entities` → `TranscriptionConfig.EnableEntities`
- `--sentiment` → `SentimentAnalysisConfig: &SentimentAnalysisConfig{}`
- `--summarize` → `SummarizationConfig: &SummarizationConfig{}`
- `--chapters` → `AutoChaptersConfig: &AutoChaptersConfig{}`
- `--topics` → `TopicDetectionConfig: &TopicDetectionConfig{}`
- `--translate` → `TranslationConfig: &TranslationConfig{TargetLanguages: [...]}`
- `--audio-events` → `AudioEventsConfig: &AudioEventsConfig{}`
- `--audio-url` → `FetchData: &FetchData{URL: ...}`
- `--notification-url` → `NotificationConfig: []NotificationEntry{{URL: ...}}`
- `--tracking-title/reference/tags` → `Tracking: &Tracking{...}`

**RT Transcribe flags → `models.AudioFormat` + `models.RTTranscriptionConfig`**:
- `--encoding` → `AudioFormat.Encoding`
- `--sample-rate` → `AudioFormat.SampleRate`
- `--audio-type` → `AudioFormat.Type` (default: "raw")
- `--language` → `RTTranscriptionConfig.Language`
- `--partials` → `RTTranscriptionConfig.EnablePartials`
- `--max-delay` → `RTTranscriptionConfig.MaxDelay`
- `--max-delay-mode` → `RTTranscriptionConfig.MaxDelayMode`
- `--translate` → `RTTranscriptionConfig.TranslationConfig`

**Auth flags → `client.ConnectionSettings` + `client.AuthProvider`**:
- `--api-key` → `ConnectionSettings.APIKey`
- `--batch-url` → `ConnectionSettings.BatchURL`
- `--rt-url` → `ConnectionSettings.RealtimeURL`
- `--auth-mode jwt` → use `client.JWTAuth` instead of `client.APIKeyAuth`
- `--jwt-ttl` → `JWTAuth.TTL`
- `--jwt-type` → `JWTAuth.Type`

## Library Types Used (no changes needed)

The CLI consumes these existing types directly — no new model types required:

**From `client/`**: `ConnectionSettings`, `APIKeyAuth`, `JWTAuth`, `BatchClient`, `RealTimeClient`, `APIError`, `WebSocketCloseError`

**From `models/`**: `BatchJobConfig`, `TranscriptionConfig`, `RTTranscriptionConfig`, `AudioFormat`, `TranscriptResult`, `JobInfo`, `ResultItem`, `SentimentAnalysis`, `Topics`, `Chapter`, `Summary`, `TranslationSegment`, `AudioEvent`, `DiscoveryFeatures`, all message types for real-time callbacks

## State Transitions

### Batch Job Lifecycle (from CLI perspective)

```
[submit] → Running → [poll status] → Done → [get transcript] → Output
                                    → Failed → Error message
            → [Ctrl+C] → Print current status, exit
            → [timeout] → Print timeout message, exit
```

### Real-Time Session Lifecycle

```
[connect] → Connected → [start recognition] → Streaming
→ [send audio chunks] → Receiving transcripts → [EOF/Ctrl+C]
→ [send EndOfStream] → Draining (wait up to 5s) → [EndOfTranscript] → Exit
```
