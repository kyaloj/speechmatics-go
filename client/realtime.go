package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/jsgoecke/speechmatics-go/models"
)

// RealTimeClient handles real-time transcription via WebSocket.
// It connects to the Speechmatics real-time API, sends audio data in binary
// frames, and dispatches server messages to registered callbacks.
type RealTimeClient struct {
	realtimeURL string
	auth        AuthProvider
	conn        *websocket.Conn
	writeMu     sync.Mutex
	seqNo       int

	// Callbacks for server messages.
	onRecognitionStarted func(models.RecognitionStartedMessage)
	onAudioAdded         func(models.AudioAddedMessage)
	onTranscript         func(models.TranscriptMessage)
	onPartialTranscript  func(models.TranscriptMessage)
	onTranslation        func(models.TranslationMessage)
	onPartialTranslation func(models.TranslationMessage)
	onEndOfUtterance     func(models.EndOfUtteranceMessage)
	onEndOfTranscript    func(models.EndOfTranscriptMessage)
	onAudioEventStarted  func(models.AudioEventMessage)
	onAudioEventEnded    func(models.AudioEventMessage)
	onInfo               func(models.InfoMessage)
	onWarning            func(models.WarningMessage)
	onError              func(models.ErrorMessage)
	onUnknownMessage     func(string, []byte) // message type, raw data

	endOfTranscriptCh chan struct{}
	readerDone        chan struct{}
}

// NewRealTimeClient creates a new RealTimeClient with the given connection settings
// and authentication provider. The RealtimeURL is resolved from settings, falling
// back to the SPEECHMATICS_RT_URL environment variable, and then to the default
// wss://eu2.rt.speechmatics.com/v2.
func NewRealTimeClient(settings ConnectionSettings, auth AuthProvider) *RealTimeClient {
	url := settings.RealtimeURL
	if url == "" {
		if v := os.Getenv(EnvRTURL); v != "" {
			url = v
		} else {
			url = DefaultRealtimeURL
		}
	}
	return &RealTimeClient{
		realtimeURL: url,
		auth:        auth,
	}
}

// OnRecognitionStarted registers a callback invoked when the server confirms
// that recognition has started.
func (c *RealTimeClient) OnRecognitionStarted(fn func(models.RecognitionStartedMessage)) {
	c.onRecognitionStarted = fn
}

// OnAudioAdded registers a callback invoked when the server acknowledges
// receipt of an audio chunk.
func (c *RealTimeClient) OnAudioAdded(fn func(models.AudioAddedMessage)) {
	c.onAudioAdded = fn
}

// OnTranscript registers a callback invoked when the server sends a final
// transcript result (AddTranscript).
func (c *RealTimeClient) OnTranscript(fn func(models.TranscriptMessage)) {
	c.onTranscript = fn
}

// OnPartialTranscript registers a callback invoked when the server sends a
// partial transcript result (AddPartialTranscript).
func (c *RealTimeClient) OnPartialTranscript(fn func(models.TranscriptMessage)) {
	c.onPartialTranscript = fn
}

// OnTranslation registers a callback invoked when the server sends a final
// translation result (AddTranslation).
func (c *RealTimeClient) OnTranslation(fn func(models.TranslationMessage)) {
	c.onTranslation = fn
}

// OnPartialTranslation registers a callback invoked when the server sends a
// partial translation result (AddPartialTranslation).
func (c *RealTimeClient) OnPartialTranslation(fn func(models.TranslationMessage)) {
	c.onPartialTranslation = fn
}

// OnEndOfUtterance registers a callback invoked when the server signals the
// end of an utterance (a natural pause or silence boundary).
func (c *RealTimeClient) OnEndOfUtterance(fn func(models.EndOfUtteranceMessage)) {
	c.onEndOfUtterance = fn
}

// OnEndOfTranscript registers a callback invoked when the server signals
// that all audio has been processed and the session is complete.
func (c *RealTimeClient) OnEndOfTranscript(fn func(models.EndOfTranscriptMessage)) {
	c.onEndOfTranscript = fn
}

// OnAudioEventStarted registers a callback invoked when the server detects
// the start of an audio event (e.g. music, laughter).
func (c *RealTimeClient) OnAudioEventStarted(fn func(models.AudioEventMessage)) {
	c.onAudioEventStarted = fn
}

// OnAudioEventEnded registers a callback invoked when the server detects
// the end of an audio event.
func (c *RealTimeClient) OnAudioEventEnded(fn func(models.AudioEventMessage)) {
	c.onAudioEventEnded = fn
}

// OnInfo registers a callback invoked when the server sends an informational
// message about the session.
func (c *RealTimeClient) OnInfo(fn func(models.InfoMessage)) {
	c.onInfo = fn
}

// OnWarning registers a callback invoked when the server sends a warning
// about a non-fatal issue.
func (c *RealTimeClient) OnWarning(fn func(models.WarningMessage)) {
	c.onWarning = fn
}

// OnError registers a callback invoked when the server sends a fatal error
// message that will close the session.
func (c *RealTimeClient) OnError(fn func(models.ErrorMessage)) {
	c.onError = fn
}

// OnUnknownMessage registers a callback invoked when the server sends a
// message with an unrecognized type. The callback receives the message type
// string and the raw JSON data.
func (c *RealTimeClient) OnUnknownMessage(fn func(string, []byte)) {
	c.onUnknownMessage = fn
}

// Connect establishes a WebSocket connection to the Speechmatics real-time API.
// It obtains a Bearer token from the AuthProvider and dials the WebSocket endpoint.
// After connecting, it starts the reader goroutine to process incoming messages.
func (c *RealTimeClient) Connect(ctx context.Context) error {
	token, err := c.auth.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get auth token: %w", err)
	}

	header := http.Header{}
	header.Set("Authorization", "Bearer "+token)

	dialer := websocket.DefaultDialer
	conn, _, err := dialer.DialContext(ctx, c.realtimeURL, header)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket at %s: %w", c.realtimeURL, err)
	}

	c.conn = conn
	c.endOfTranscriptCh = make(chan struct{})
	c.readerDone = make(chan struct{})

	go c.readMessages()

	return nil
}

// StartRecognition sends the StartRecognition message to begin a transcription
// session with the specified audio format and transcription configuration.
func (c *RealTimeClient) StartRecognition(ctx context.Context, audioFormat models.AudioFormat, config models.RTTranscriptionConfig) error {
	msg := models.StartRecognitionMessage{
		Message:             "StartRecognition",
		AudioFormat:         audioFormat,
		TranscriptionConfig: config,
	}
	return c.sendJSON(msg)
}

// SendAudio sends raw audio data as a binary WebSocket frame. The sequence
// number is incremented atomically for each chunk sent. This method is safe
// for concurrent use.
func (c *RealTimeClient) SendAudio(data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	c.seqNo++
	return c.conn.WriteMessage(websocket.BinaryMessage, data)
}

// SendEndOfStream signals to the server that no more audio data will be sent.
// The message includes the last sequence number so the server knows when all
// audio has been acknowledged.
func (c *RealTimeClient) SendEndOfStream() error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	msg := models.EndOfStreamMessage{
		Message:   "EndOfStream",
		LastSeqNo: c.seqNo,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal EndOfStream message: %w", err)
	}
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// ForceEndOfUtterance sends a request to the server to immediately finalize
// the current utterance and emit an EndOfUtterance event.
func (c *RealTimeClient) ForceEndOfUtterance(ctx context.Context) error {
	msg := models.ForceEndOfUtteranceMessage{
		Message: "ForceEndOfUtterance",
	}
	return c.sendJSON(msg)
}

// SetRecognitionConfig sends an updated transcription configuration to the
// server mid-session without restarting recognition.
func (c *RealTimeClient) SetRecognitionConfig(ctx context.Context, config models.RTTranscriptionConfig) error {
	msg := models.SetRecognitionConfigMessage{
		Message:             "SetRecognitionConfig",
		TranscriptionConfig: config,
	}
	return c.sendJSON(msg)
}

// WaitForEndOfTranscript blocks until the server sends an EndOfTranscript
// message or the context is cancelled. This is typically called after
// SendEndOfStream to wait for the server to finish processing.
func (c *RealTimeClient) WaitForEndOfTranscript(ctx context.Context) error {
	select {
	case <-c.endOfTranscriptCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close closes the WebSocket connection and waits for the reader goroutine
// to finish. It sends a proper WebSocket close frame before closing.
func (c *RealTimeClient) Close() error {
	if c.conn == nil {
		return nil
	}

	// Send a close frame to the server.
	err := c.conn.WriteMessage(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
	)

	// Close the underlying connection regardless of whether the close frame succeeded.
	closeErr := c.conn.Close()

	// Wait for the reader goroutine to finish.
	if c.readerDone != nil {
		<-c.readerDone
	}

	if err != nil {
		return fmt.Errorf("failed to send WebSocket close frame: %w", err)
	}
	return closeErr
}

// readMessages runs in a goroutine and continuously reads text messages from
// the WebSocket connection. Each message is parsed to determine its type and
// dispatched to the appropriate callback. The goroutine exits when a read
// error occurs (including normal close).
func (c *RealTimeClient) readMessages() {
	defer close(c.readerDone)

	for {
		messageType, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		// Only process text messages; skip binary frames from the server.
		if messageType != websocket.TextMessage {
			continue
		}

		// Extract the message type field from the JSON envelope.
		var envelope struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(data, &envelope); err != nil {
			continue
		}

		switch envelope.Message {
		case "RecognitionStarted":
			if c.onRecognitionStarted != nil {
				var msg models.RecognitionStartedMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onRecognitionStarted(msg)
				}
			}

		case "AudioAdded":
			if c.onAudioAdded != nil {
				var msg models.AudioAddedMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onAudioAdded(msg)
				}
			}

		case "AddTranscript":
			if c.onTranscript != nil {
				var msg models.TranscriptMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onTranscript(msg)
				}
			}

		case "AddPartialTranscript":
			if c.onPartialTranscript != nil {
				var msg models.TranscriptMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onPartialTranscript(msg)
				}
			}

		case "AddTranslation":
			if c.onTranslation != nil {
				var msg models.TranslationMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onTranslation(msg)
				}
			}

		case "AddPartialTranslation":
			if c.onPartialTranslation != nil {
				var msg models.TranslationMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onPartialTranslation(msg)
				}
			}

		case "EndOfUtterance":
			if c.onEndOfUtterance != nil {
				var msg models.EndOfUtteranceMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onEndOfUtterance(msg)
				}
			}

		case "EndOfTranscript":
			if c.onEndOfTranscript != nil {
				var msg models.EndOfTranscriptMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onEndOfTranscript(msg)
				}
			}
			close(c.endOfTranscriptCh)

		case "AudioEventStarted":
			if c.onAudioEventStarted != nil {
				var msg models.AudioEventMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onAudioEventStarted(msg)
				}
			}

		case "AudioEventEnded":
			if c.onAudioEventEnded != nil {
				var msg models.AudioEventMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onAudioEventEnded(msg)
				}
			}

		case "Info":
			if c.onInfo != nil {
				var msg models.InfoMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onInfo(msg)
				}
			}

		case "Warning":
			if c.onWarning != nil {
				var msg models.WarningMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onWarning(msg)
				}
			}

		case "Error":
			if c.onError != nil {
				var msg models.ErrorMessage
				if json.Unmarshal(data, &msg) == nil {
					c.onError(msg)
				}
			}

		default:
			if c.onUnknownMessage != nil {
				c.onUnknownMessage(envelope.Message, data)
			}
		}
	}
}

// sendJSON marshals the given message to JSON and sends it as a text WebSocket
// frame. It acquires the write mutex for thread safety.
func (c *RealTimeClient) sendJSON(msg interface{}) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return c.conn.WriteMessage(websocket.TextMessage, data)
}
