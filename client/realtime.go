// Package client provides Go client implementations for the Speechmatics API.
// This package includes both batch and real-time transcription clients,
// offering comprehensive speech-to-text functionality with proper error handling,
// configuration management, and connection lifecycle management.
package client

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/jsgoecke/speechmatics-go/models"

	"github.com/gorilla/websocket"
)

// RealTimeTranscriptionConfig holds configuration for real-time transcription
type RealTimeTranscriptionConfig struct {
	Language            string   `json:"language"`
	EnablePartials      bool     `json:"enable_partials"`
	EnableEntities      bool     `json:"enable_entities"`
	AdditionalVocab     []string `json:"additional_vocab,omitempty"`
	DiariazationEnabled bool     `json:"diarization,omitempty"`
	PunctuationOverhaul bool     `json:"punctuation_overhaul,omitempty"`
}

// RealTimeMessage represents a message from the real-time API
type RealTimeMessage struct {
	Message string   `json:"message"`
	ID      string   `json:"id,omitempty"`
	Results []Result `json:"results,omitempty"`
	Audio   string   `json:"audio,omitempty"`
	Format  string   `json:"format,omitempty"`
}

// Result represents a transcription result
type Result struct {
	Alternatives []Alternative `json:"alternatives"`
	Final        bool          `json:"final"`
	StartTime    float64       `json:"start_time"`
	EndTime      float64       `json:"end_time"`
}

// Alternative represents a transcription alternative
type Alternative struct {
	Content    string  `json:"content"`
	Language   string  `json:"language,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
}

// RealTimeTranscriptionCallback is called when transcription results are received
type RealTimeTranscriptionCallback func(message RealTimeMessage)

// RealTimeClient handles real-time transcription via WebSocket
type RealTimeClient struct {
	settings   models.ConnectionSettings
	config     RealTimeTranscriptionConfig
	conn       *websocket.Conn
	callback   RealTimeTranscriptionCallback
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	writeMutex sync.Mutex
	connected  bool
}

// NewRealTimeClient creates a new real-time transcription client
func NewRealTimeClient(settings models.ConnectionSettings) *RealTimeClient {
	return &RealTimeClient{
		settings: settings,
		config: RealTimeTranscriptionConfig{
			Language:       "en",
			EnablePartials: true,
			EnableEntities: false,
		},
	}
}

// SetConfig sets the transcription configuration
func (rtc *RealTimeClient) SetConfig(config RealTimeTranscriptionConfig) {
	rtc.config = config
}

// SetCallback sets the callback function for handling transcription results
func (rtc *RealTimeClient) SetCallback(callback RealTimeTranscriptionCallback) {
	rtc.callback = callback
}

// Connect establishes a WebSocket connection to the real-time API
func (rtc *RealTimeClient) Connect() error {
	if rtc.connected {
		return fmt.Errorf("already connected")
	}

	rtc.ctx, rtc.cancel = context.WithCancel(context.Background())

	// Construct WebSocket URL
	u := url.URL{
		Scheme: "wss",
		Host:   rtc.settings.BaseURL[len("https://"):],
		Path:   "/v2/realtime",
	}

	// Create HTTP headers
	header := http.Header{}
	header.Set("Authorization", "Bearer "+rtc.settings.APIKey)

	// Create dialer with TLS configuration
	dialer := websocket.DefaultDialer
	dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: false}

	// Connect to WebSocket
	conn, _, err := dialer.Dial(u.String(), header)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	rtc.conn = conn
	rtc.connected = true

	// Start reader and writer goroutines
	rtc.wg.Add(2)
	go rtc.reader()
	go rtc.writer()

	return nil
}

// Disconnect closes the WebSocket connection
func (rtc *RealTimeClient) Disconnect() error {
	if !rtc.connected {
		return nil
	}

	// Cancel context to signal goroutines to stop
	if rtc.cancel != nil {
		rtc.cancel()
	}

	// Close WebSocket connection
	if rtc.conn != nil {
		err := rtc.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		if err != nil {
			// Log error but continue with cleanup
		}
		rtc.conn.Close()
	}

	// Wait for goroutines to finish
	rtc.wg.Wait()

	rtc.connected = false
	return nil
}

// SendAudio sends audio data for transcription
func (rtc *RealTimeClient) SendAudio(audioData []byte, format string) error {
	if !rtc.connected {
		return fmt.Errorf("not connected")
	}

	message := RealTimeMessage{
		Message: "AddAudio",
		Audio:   string(audioData), // Base64 encoded audio data would be used in practice
		Format:  format,
	}

	return rtc.sendMessage(message)
}

// StartRecognition starts the recognition process
func (rtc *RealTimeClient) StartRecognition() error {
	if !rtc.connected {
		return fmt.Errorf("not connected")
	}

	message := RealTimeMessage{
		Message: "StartRecognition",
	}

	// Send configuration as part of the start message
	configData, err := json.Marshal(rtc.config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	message.ID = string(configData)

	return rtc.sendMessage(message)
}

// StopRecognition stops the recognition process
func (rtc *RealTimeClient) StopRecognition() error {
	if !rtc.connected {
		return fmt.Errorf("not connected")
	}

	message := RealTimeMessage{
		Message: "StopRecognition",
	}

	return rtc.sendMessage(message)
}

// IsConnected returns true if the client is connected
func (rtc *RealTimeClient) IsConnected() bool {
	return rtc.connected
}

// reader handles incoming WebSocket messages
func (rtc *RealTimeClient) reader() {
	defer rtc.wg.Done()

	for {
		select {
		case <-rtc.ctx.Done():
			return
		default:
			_, data, err := rtc.conn.ReadMessage()
			if err != nil {
				if rtc.callback != nil {
					rtc.callback(RealTimeMessage{
						Message: "Error",
						ID:      fmt.Sprintf("Read error: %v", err),
					})
				}
				return
			}

			var message RealTimeMessage
			if err := json.Unmarshal(data, &message); err != nil {
				if rtc.callback != nil {
					rtc.callback(RealTimeMessage{
						Message: "Error",
						ID:      fmt.Sprintf("Failed to parse message: %v", err),
					})
				}
				continue
			}

			if rtc.callback != nil {
				rtc.callback(message)
			}
		}
	}
}

// writer handles outgoing WebSocket messages (placeholder for future use)
func (rtc *RealTimeClient) writer() {
	defer rtc.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-rtc.ctx.Done():
			return
		case <-ticker.C:
			// Send ping to keep connection alive
			rtc.writeMutex.Lock()
			if err := rtc.conn.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
				rtc.writeMutex.Unlock()
				return
			}
			rtc.writeMutex.Unlock()
		}
	}
}

// sendMessage sends a message through the WebSocket connection
func (rtc *RealTimeClient) sendMessage(message RealTimeMessage) error {
	rtc.writeMutex.Lock()
	defer rtc.writeMutex.Unlock()

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return rtc.conn.WriteMessage(websocket.TextMessage, data)
}
