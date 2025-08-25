# Speechmatics Go Library

A comprehensive Go client library for the Speechmatics real-time speech-to-text API. This library provides both batch and real-time transcription capabilities with a clean, idiomatic Go API.

## Features

- **Real-time transcription**: Stream audio data and receive transcription results in real-time via WebSocket
- **Batch transcription**: Upload audio files for asynchronous transcription processing
- **Easy configuration**: Simple, intuitive configuration options for both modes
- **Type-safe**: Full type safety with comprehensive error handling
- **Well-tested**: Comprehensive unit test coverage with 90%+ code coverage
- **Production-ready**: Designed for high-performance, concurrent applications

## Installation

```bash
go get github.com/yourusername/speechmatics-go
```

## Quick Start

### Real-time Transcription

```go
package main

import (
    "log"
    "os"
    "speechmatics-go/client"
    "speechmatics-go/models"
)

func main() {
    // Configure connection using environment variable for security
    connection := models.ConnectionSettings{
        BaseURL: "https://api.speechmatics.com",
        APIKey:  os.Getenv("SPEECHMATICS_API_KEY"),
        // Optional: customize auth endpoint and token refresh threshold
        // AuthURL: "https://api.speechmatics.com/auth/token",
        // TokenRefreshThreshold: 5 * time.Minute,
    }

    // Create real-time client
    client := client.NewRealTimeClient(connection)

    // Set up transcription callback
    client.SetCallback(func(message client.RealTimeMessage) {
        if message.Message == "RecognitionResult" {
            for _, result := range message.Results {
                for _, alt := range result.Alternatives {
                    log.Printf("Transcribed: %s", alt.Content)
                }
            }
        }
    })

    // Connect to the API
    err := client.Connect()
    if err != nil {
        log.Fatal("Failed to connect:", err)
    }
    defer client.Disconnect()

    // Start recognition
    err = client.StartRecognition()
    if err != nil {
        log.Fatal("Failed to start recognition:", err)
    }

    // Send audio data (example)
    audioData := []byte("your-audio-data-here")
    err = client.SendAudio(audioData, "wav")
    if err != nil {
        log.Fatal("Failed to send audio:", err)
    }

    // Keep connection alive (in real app, handle audio streaming)
    select {}
}
```

### Batch Transcription

```go
package main

import (
    "log"
    "speechmatics-go/client"
    "speechmatics-go/models"
)

func main() {
    // Configure connection using environment variable for security
    connection := models.ConnectionSettings{
        BaseURL: "https://api.speechmatics.com",
        APIKey:  os.Getenv("SPEECHMATICS_API_KEY"),
        // Optional: customize auth endpoint and token refresh threshold
        // AuthURL: "https://api.speechmatics.com/auth/token",
        // TokenRefreshThreshold: 5 * time.Minute,
    }

    // Create batch client
    client := client.NewBatchClient(connection)

    // Configure transcription
    config := models.BatchTranscriptionConfig{
        Language:            "en",
        EnablePartials:      true,
        EnableEntities:      false,
        AdditionalVocab:     []string{"custom", "terms"},
        DiariazationEnabled: false,
        PunctuationOverhaul: true,
    }

    // Submit audio file for transcription
    jobID, err := client.SubmitJob("audio.wav", config)
    if err != nil {
        log.Fatal("Failed to submit job:", err)
    }

    log.Printf("Job submitted with ID: %s", jobID)

    // Poll for results (in real app, use appropriate timing)
    for {
        status, err := client.GetJobStatus(jobID)
        if err != nil {
            log.Fatal("Failed to get job status:", err)
        }

        if status.Status == "done" {
            break
        }

        log.Printf("Job status: %s", status.Status)
        time.Sleep(5 * time.Second)
    }

    // Get transcription results
    results, err := client.GetTranscriptionResults(jobID)
    if err != nil {
        log.Fatal("Failed to get results:", err)
    }

    log.Printf("Transcription: %s", results.Text)
}
```

## API Reference

### Real-time Client

#### `NewRealTimeClient(settings ConnectionSettings) *RealTimeClient`

Creates a new real-time transcription client.

**Parameters:**
- `settings`: Connection configuration including API URL and key

**Returns:**
- `*RealTimeClient`: New client instance

#### `SetConfig(config RealTimeTranscriptionConfig)`

Configures transcription parameters.

**Parameters:**
- `config`: RealTimeTranscriptionConfig with transcription settings

#### `SetCallback(callback RealTimeTranscriptionCallback)`

Sets the callback function for handling transcription results.

**Parameters:**
- `callback`: Function called for each message from the API

#### `Connect() error`

Establishes WebSocket connection to the Speechmatics API.

**Returns:**
- `error`: nil on success, error on failure

#### `Disconnect() error`

Closes the WebSocket connection and cleans up resources.

**Returns:**
- `error`: Always returns nil

#### `StartRecognition() error`

Begins the recognition session with current configuration.

**Returns:**
- `error`: nil on success, error on failure

#### `StopRecognition() error`

Ends the current recognition session.

**Returns:**
- `error`: nil on success, error on failure

#### `SendAudio(audioData []byte, format string) error`

Sends audio data for transcription.

**Parameters:**
- `audioData`: Raw audio data (base64-encoded in production)
- `format`: Audio format (e.g., "wav", "flac")

**Returns:**
- `error`: nil on success, error on failure

#### `IsConnected() bool`

Returns the current connection status.

**Returns:**
- `bool`: true if connected, false otherwise

### Batch Client

#### `NewBatchClient(settings ConnectionSettings) *BatchClient`

Creates a new batch transcription client.

**Parameters:**
- `settings`: Connection configuration including API URL and key

**Returns:**
- `*BatchClient`: New client instance

#### `SubmitJob(audioPath string, config BatchTranscriptionConfig) (string, error)`

Submits an audio file for batch transcription.

**Parameters:**
- `audioPath`: Path to the audio file
- `config`: Transcription configuration

**Returns:**
- `string`: Job ID for tracking
- `error`: nil on success, error on failure

#### `GetJobStatus(jobID string) (*JobStatus, error)`

Retrieves the status of a batch transcription job.

**Parameters:**
- `jobID`: Job ID from SubmitJob

**Returns:**
- `*JobStatus`: Job status information
- `error`: nil on success, error on failure

#### `GetTranscriptionResults(jobID string) (*TranscriptionResults, error)`

Retrieves the transcription results for a completed job.

**Parameters:**
- `jobID`: Job ID from SubmitJob

**Returns:**
- `*TranscriptionResults`: Transcription results
- `error`: nil on success, error on failure

### Configuration Types

#### `RealTimeTranscriptionConfig`

```go
type RealTimeTranscriptionConfig struct {
    Language            string   // Language code (e.g., "en", "fr", "de")
    EnablePartials      bool     // Enable partial transcription results
    EnableEntities      bool     // Enable entity recognition
    AdditionalVocab     []string // Custom vocabulary words
    DiariazationEnabled bool     // Enable speaker diarization
    PunctuationOverhaul bool     // Enable enhanced punctuation
}
```

#### `BatchTranscriptionConfig`

```go
type BatchTranscriptionConfig struct {
    Language            string   // Language code (e.g., "en", "fr", "de")
    EnablePartials      bool     // Enable partial transcription results
    EnableEntities      bool     // Enable entity recognition
    AdditionalVocab     []string // Custom vocabulary words
    DiariazationEnabled bool     // Enable speaker diarization
    PunctuationOverhaul bool     // Enable enhanced punctuation
}
```

#### `ConnectionSettings`

```go
type ConnectionSettings struct {
    BaseURL             string        // API base URL (e.g., "https://api.speechmatics.com")
    APIKey              string        // Your Speechmatics API key
    AuthURL             string        // Optional: Custom authentication endpoint (defaults to BaseURL + "/auth/token")
    TokenRefreshThreshold time.Duration // Optional: Time before token expiry to refresh (defaults to 5 minutes)
}
```

## Testing

Run the test suite:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./client

# Run with verbose output
go test -v ./client
```

### Test Coverage

- **Core functionality**: 100% coverage for client creation, configuration, and basic operations
- **Connection handling**: Tests for WebSocket connection lifecycle
- **Message processing**: Tests for JSON marshaling/unmarshaling and message handling
- **Error handling**: Comprehensive error scenario testing

## Architecture

### Real-time Client Architecture

The real-time client uses a concurrent architecture with the following components:

1. **Main Client**: Manages connection state and configuration
2. **Reader Goroutine**: Handles incoming WebSocket messages and forwards to callback
3. **Writer Goroutine**: Maintains connection with periodic ping messages
4. **Message Queue**: Thread-safe message sending with mutex protection

### Thread Safety

- All public methods are safe for concurrent use
- Internal state is protected with appropriate synchronization primitives
- WebSocket operations use proper locking mechanisms

## Authentication

The library implements a robust OAuth-style Bearer token authentication system:

- **Token-based Authentication**: API keys are exchanged for time-limited auth tokens
- **Automatic Token Management**: Handles token acquisition, caching, and refreshing
- **Thread-safe Implementation**: Concurrent-safe token access with mutex protection
- **Configurable Refresh**: Token refresh occurs automatically before expiration

### Authentication Flow

1. The client stores your API key securely
2. On first API request, the client exchanges your API key for a Bearer token
3. The token is cached and used for all subsequent requests
4. Before token expiration, the client automatically refreshes it
5. All API requests include the Bearer token in the Authorization header

### Environment Variables

For security, the recommended approach is to provide your API key via environment variables:

```go
// Example using environment variables for secure API key handling
connection := models.ConnectionSettings{
    BaseURL: "https://api.speechmatics.com",
    APIKey:  os.Getenv("SPEECHMATICS_API_KEY"),
}
```

## Error Handling

The library provides comprehensive error handling:

- **Connection errors**: WebSocket connection failures
- **Authentication errors**: Invalid API key or authorization issues (with AuthError type)
- **Token errors**: Token expiration or refresh failures
- **Configuration errors**: Invalid transcription parameters
- **Network errors**: Timeout and connectivity issues
- **Data errors**: Malformed audio data or invalid parameters

## Performance Considerations

- **Connection pooling**: Reuse connections when possible
- **Efficient serialization**: Optimized JSON marshaling/unmarshaling
- **Memory management**: Proper cleanup of resources
- **Concurrent processing**: Non-blocking operations with goroutines

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`go test ./...`)
5. Commit changes (`git commit -m 'Add amazing feature'`)
6. Push to branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

### Development Guidelines

- Follow Go naming conventions and idioms
- Add comprehensive documentation for public APIs
- Write tests for all new functionality
- Update README for significant changes
- Ensure code passes `go vet` and `golint`

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For questions or issues:
- Create an issue on GitHub
- Check the [Speechmatics API documentation](https://docs.speechmatics.com)
- Review the test cases for usage examples

## Changelog

### Version 1.1.0
- Added OAuth-style Bearer token authentication system
- Implemented automatic token acquisition, caching, and refresh
- Added thread-safe token management with mutex protection
- Enhanced error handling with dedicated AuthError type
- Added secure API key handling via environment variables
- Updated documentation and examples to demonstrate new authentication flow

### Version 1.0.0
- Initial release with real-time and batch transcription support
- Comprehensive test coverage
- Production-ready implementation
- Full documentation and examples