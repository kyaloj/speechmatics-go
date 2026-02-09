# Operations Runbook

## Authentication

### Direct API Key
```go
auth := &client.APIKeyAuth{APIKey: "your-api-key"}
// Or via environment variable:
// export SPEECHMATICS_API_KEY="your-api-key"
auth := &client.APIKeyAuth{} // reads from env
```

### JWT Authentication (Enhanced Security)
```go
auth := &client.JWTAuth{
    APIKey: "your-long-lived-key",
    TTL:    3600,  // 1 hour
    Type:   "batch", // or "rt" for real-time
}
```

## Batch Transcription

### Submit a Job
```go
settings := client.ConnectionSettings{}
settings.Resolve()
bc := client.NewBatchClient(settings, auth)

config := models.BatchJobConfig{
    Type: "transcription",
    TranscriptionConfig: &models.TranscriptionConfig{
        Language: "en",
    },
}

jobID, err := bc.SubmitJob(ctx, config, audioReader, "audio.wav")
```

### Poll for Completion
```go
for {
    status, _ := bc.GetJobStatus(ctx, jobID)
    if status.Job.Status == "done" { break }
    if status.Job.Status == "rejected" { log.Fatal("rejected") }
    time.Sleep(5 * time.Second)
}
result, _ := bc.GetTranscriptionResult(ctx, jobID)
```

### Get Transcript in Different Formats
```go
text, _ := bc.GetTranscriptionText(ctx, jobID)   // Plain text
srt, _ := bc.GetTranscriptionSRT(ctx, jobID)     // SRT subtitles
result, _ := bc.GetTranscriptionResult(ctx, jobID) // Full JSON
```

## Real-Time Transcription

### Connect and Stream
```go
rtc := client.NewRealTimeClient(settings, auth)
rtc.OnAddTranscript(func(msg models.AddTranscriptMessage) {
    fmt.Println(msg.Metadata.Transcript)
})
rtc.Connect(ctx)
rtc.StartRecognition(ctx, audioFormat, config)

// Stream audio as binary frames
for chunk := range audioChunks {
    rtc.SendAudio(chunk)
}

rtc.SendEndOfStream()
rtc.WaitForEndOfTranscript(ctx)
rtc.Close()
```

## Error Handling

### API Errors
```go
var apiErr *client.APIError
if errors.As(err, &apiErr) {
    switch apiErr.StatusCode {
    case 401: // Unauthorized
    case 429: // Rate limited
    case 404: // Not found
    }
}
```

### WebSocket Errors
```go
var wsErr *client.WebSocketCloseError
if errors.As(err, &wsErr) {
    fmt.Printf("Close code: %d, type: %s\n", wsErr.Code, wsErr.Type)
}
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SPEECHMATICS_API_KEY` | API key for authentication | (required) |
| `SPEECHMATICS_BATCH_URL` | Batch API base URL | `https://asr.api.speechmatics.com/v2` |
| `SPEECHMATICS_RT_URL` | Real-time WebSocket URL | `wss://eu2.rt.speechmatics.com/v2` |

## Regional Endpoints

| Region | Batch URL | Real-Time URL |
|--------|-----------|---------------|
| US (default) | `https://asr.api.speechmatics.com/v2` | `wss://rt.speechmatics.com/v2` |
| EU | `https://eu2.asr.api.speechmatics.com/v2` | `wss://eu2.rt.speechmatics.com/v2` |
| AU | `https://au.asr.api.speechmatics.com/v2` | `wss://au.rt.speechmatics.com/v2` |
