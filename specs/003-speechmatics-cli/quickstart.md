# Quickstart: Speechmatics CLI

**Feature**: 003-speechmatics-cli | **Date**: 2025-02-09

## Installation

```bash
go install github.com/jsgoecke/speechmatics-go/cmd/speechmatics@latest
```

## Setup

```bash
export SPEECHMATICS_API_KEY="your-api-key-here"
```

Or create `~/.speechmatics/config.yaml`:

```yaml
api_key: "your-api-key-here"
language: "en"
operating_point: "enhanced"
```

## Batch Transcription

### Submit and wait for results

```bash
speechmatics batch submit --audio-file recording.wav --language en --wait
```

### Submit with intelligence features

```bash
speechmatics batch submit --audio-file recording.wav --language en --wait \
  --sentiment --summarize --chapters --topics --translate es,de
```

### Submit and manage manually

```bash
# Submit job
JOB_ID=$(speechmatics batch submit --audio-file recording.wav --language en --quiet)

# Check status
speechmatics batch status --job-id $JOB_ID

# Get transcript when done
speechmatics batch transcript --job-id $JOB_ID --format json
speechmatics batch transcript --job-id $JOB_ID --format text
speechmatics batch transcript --job-id $JOB_ID --format srt
```

### Submit from remote URL

```bash
speechmatics batch submit --audio-url https://example.com/audio.wav --language en --wait
```

### List and delete jobs

```bash
speechmatics batch list --limit 10
speechmatics batch delete --job-id abc123
speechmatics batch delete --job-id abc123 --force
```

## Real-Time Transcription

### From audio file

```bash
speechmatics rt transcribe --audio-file audio.raw --language en \
  --encoding pcm_s16le --sample-rate 16000
```

### From stdin (pipe)

```bash
ffmpeg -i input.mp4 -f s16le -ar 16000 -ac 1 - | \
  speechmatics rt transcribe --language en --encoding pcm_s16le --sample-rate 16000
```

### With partials and translation

```bash
speechmatics rt transcribe --audio-file audio.raw --language en \
  --encoding pcm_s16le --sample-rate 16000 \
  --partials --translate es
```

## Feature Discovery

```bash
speechmatics features
speechmatics features --language en
speechmatics features --output json
```

## Output Modes

```bash
# Human-readable (default)
speechmatics batch transcript --job-id abc123

# JSON for scripting
speechmatics batch transcript --job-id abc123 --output json

# Quiet (minimal output)
speechmatics batch submit --audio-file recording.wav --language en --quiet

# Verbose (debug)
speechmatics batch submit --audio-file recording.wav --language en --verbose
```

## JWT Authentication

```bash
speechmatics batch submit --audio-file recording.wav --language en \
  --auth-mode jwt --jwt-ttl 60 --jwt-type batch --wait
```

## Version

```bash
speechmatics version
speechmatics --version
```
