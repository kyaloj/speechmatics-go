# Development Runbook

## Getting Started

### Prerequisites
- Go 1.24+
- A Speechmatics API key (get one at https://portal.speechmatics.com)

### Setup
```bash
git clone https://github.com/jsgoecke/speechmatics-go.git
cd speechmatics-go
export SPEECHMATICS_API_KEY="your-api-key"
```

### Running Tests
```bash
go test ./...              # All tests
go test -race ./...        # With race detector
go test -cover ./...       # With coverage
go test -v ./client        # Verbose client tests
go vet ./...               # Static analysis
```

### Building Examples
```bash
go build ./examples/batch/...
go build ./examples/realtime/...
```

## Architecture Overview

The library uses a shared authentication layer (`AuthProvider` interface) with two transport-specific clients:
- `BatchClient` -- HTTP client for batch transcription jobs
- `RealTimeClient` -- WebSocket client for real-time streaming

### Package Layout
```
client/       # Client implementations and auth
  auth.go     # ConnectionSettings, AuthProvider, APIKeyAuth, JWTAuth
  batch.go    # BatchClient (HTTP)
  realtime.go # RealTimeClient (WebSocket)
  errors.go   # APIError, WebSocketCloseError
models/       # Data structures for API
  config.go            # Batch job config types
  batch_response.go    # Response types
  realtime_messages.go # WebSocket message types
```

## Common Tasks

### Adding a New Batch Config Option
1. Add the struct/field to `models/config.go`
2. Add JSON round-trip test to `models/config_test.go`
3. Verify with `go test -v ./models/`

### Adding a New Real-Time Message Type
1. Add the struct to `models/realtime_messages.go`
2. Add serialization test to `models/realtime_messages_test.go`
3. Add callback field to `RealTimeClient` in `client/realtime.go`
4. Add registration method `On{MessageType}`
5. Add case to `readMessages()` switch
6. Add dispatch test to `client/realtime_test.go`

### Adding a New Batch Endpoint
1. Add method to `BatchClient` in `client/batch.go`
2. Add response type to `models/batch_response.go` if needed
3. Add httptest mock test to `client/batch_test.go`

## Troubleshooting

### Tests fail with "undefined" errors
All model types must be in the `models` package. Check that `config.go`, `batch_response.go`, and `realtime_messages.go` all exist.

### WebSocket tests hang
Ensure mock servers have proper cleanup: `defer server.Close()`, `defer conn.Close()`. Use timeouts in test assertions.

### Race conditions
Always run `go test -race ./...` before committing. WebSocket writes must go through `writeMu` mutex.
