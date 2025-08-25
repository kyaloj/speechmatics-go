package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jsgoecke/speechmatics-go/models"

	"github.com/gorilla/websocket"
)

// mockWebSocketServer creates a test server with WebSocket upgrade capability
func mockWebSocketServer(t *testing.T, handler func(conn *websocket.Conn)) *httptest.Server {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify authorization header
		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Bearer test-key"
		if authHeader != expectedAuth {
			t.Errorf("Expected Authorization header %s, got %s", expectedAuth, authHeader)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check URL path
		expectedPath := "/v2/realtime"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		// Upgrade to WebSocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("Failed to upgrade to WebSocket: %v", err)
			return
		}
		defer conn.Close()

		// Call the handler function with the WebSocket connection
		handler(conn)
	}))

	return server
}

func TestNewRealTimeClient(t *testing.T) {
	connection := models.ConnectionSettings{
		BaseURL: "https://test.api.com",
		APIKey:  "test-key",
	}

	client := NewRealTimeClient(connection)

	if client == nil {
		t.Fatal("NewRealTimeClient should not return nil")
	}

	if client.settings.BaseURL != connection.BaseURL {
		t.Errorf("Expected BaseURL %s, got %s", connection.BaseURL, client.settings.BaseURL)
	}

	if client.settings.APIKey != connection.APIKey {
		t.Errorf("Expected APIKey %s, got %s", connection.APIKey, client.settings.APIKey)
	}

	// Verify default config values
	if client.config.Language != "en" {
		t.Errorf("Expected default language 'en', got %s", client.config.Language)
	}

	if !client.config.EnablePartials {
		t.Error("Expected EnablePartials to be true by default")
	}
}

func TestSetConfig(t *testing.T) {
	client := NewRealTimeClient(models.ConnectionSettings{})

	config := RealTimeTranscriptionConfig{
		Language:            "fr",
		EnablePartials:      false,
		EnableEntities:      true,
		AdditionalVocab:     []string{"test"},
		DiariazationEnabled: true,
		PunctuationOverhaul: true,
	}

	client.SetConfig(config)

	if client.config.Language != config.Language {
		t.Errorf("Expected language %s, got %s", config.Language, client.config.Language)
	}

	if client.config.EnablePartials != config.EnablePartials {
		t.Errorf("Expected EnablePartials %v, got %v", config.EnablePartials, client.config.EnablePartials)
	}

	if client.config.EnableEntities != config.EnableEntities {
		t.Errorf("Expected EnableEntities %v, got %v", config.EnableEntities, client.config.EnableEntities)
	}

	if len(client.config.AdditionalVocab) != len(config.AdditionalVocab) {
		t.Errorf("Expected AdditionalVocab length %d, got %d", len(config.AdditionalVocab), len(client.config.AdditionalVocab))
	}

	if client.config.DiariazationEnabled != config.DiariazationEnabled {
		t.Errorf("Expected DiariazationEnabled %v, got %v", config.DiariazationEnabled, client.config.DiariazationEnabled)
	}

	if client.config.PunctuationOverhaul != config.PunctuationOverhaul {
		t.Errorf("Expected PunctuationOverhaul %v, got %v", config.PunctuationOverhaul, client.config.PunctuationOverhaul)
	}
}

func TestSetCallback(t *testing.T) {
	client := NewRealTimeClient(models.ConnectionSettings{})

	var called bool
	var receivedMessage RealTimeMessage

	expectedMessage := RealTimeMessage{
		Message: "Test",
		ID:      "123",
	}

	// Set callback
	client.SetCallback(func(message RealTimeMessage) {
		called = true
		receivedMessage = message
	})

	// Call the callback manually
	client.callback(expectedMessage)

	if !called {
		t.Error("Callback function was not called")
	}

	if receivedMessage.Message != expectedMessage.Message {
		t.Errorf("Expected message %s, got %s", expectedMessage.Message, receivedMessage.Message)
	}

	if receivedMessage.ID != expectedMessage.ID {
		t.Errorf("Expected ID %s, got %s", expectedMessage.ID, receivedMessage.ID)
	}
}

func TestConnectAndDisconnect(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)

	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Keep the connection open until the test is done
		wg.Wait()
	})
	defer server.Close()
	defer wg.Done()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Test connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	if !client.IsConnected() {
		t.Error("Expected IsConnected() to return true after Connect()")
	}

	// Test disconnect
	err = client.Disconnect()
	if err != nil {
		t.Fatalf("Failed to disconnect: %v", err)
	}

	if client.IsConnected() {
		t.Error("Expected IsConnected() to return false after Disconnect()")
	}
}

func TestStartRecognition(t *testing.T) {
	var messageReceived sync.WaitGroup
	messageReceived.Add(1)

	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Read StartRecognition message
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("Failed to read message: %v", err)
			return
		}

		var message RealTimeMessage
		if err := json.Unmarshal(data, &message); err != nil {
			t.Errorf("Failed to unmarshal message: %v", err)
			return
		}

		if message.Message != "StartRecognition" {
			t.Errorf("Expected message type 'StartRecognition', got %s", message.Message)
		}

		// Decode the configuration from the ID field
		var config RealTimeTranscriptionConfig
		if err := json.Unmarshal([]byte(message.ID), &config); err != nil {
			t.Errorf("Failed to unmarshal config: %v", err)
			return
		}

		if config.Language != "en" {
			t.Errorf("Expected language 'en', got %s", config.Language)
		}

		if !config.EnablePartials {
			t.Error("Expected EnablePartials to be true")
		}

		messageReceived.Done()
	})
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Start recognition
	err = client.StartRecognition()
	if err != nil {
		t.Fatalf("Failed to start recognition: %v", err)
	}

	// Wait for message to be received and validated
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		messageReceived.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Test passed
	case <-ctx.Done():
		t.Fatal("Timed out waiting for StartRecognition message")
	}
}

func TestStopRecognition(t *testing.T) {
	var messageReceived sync.WaitGroup
	messageReceived.Add(1)

	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Read StopRecognition message
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("Failed to read message: %v", err)
			return
		}

		var message RealTimeMessage
		if err := json.Unmarshal(data, &message); err != nil {
			t.Errorf("Failed to unmarshal message: %v", err)
			return
		}

		if message.Message != "StopRecognition" {
			t.Errorf("Expected message type 'StopRecognition', got %s", message.Message)
		}

		messageReceived.Done()
	})
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Stop recognition
	err = client.StopRecognition()
	if err != nil {
		t.Fatalf("Failed to stop recognition: %v", err)
	}

	// Wait for message to be received and validated
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		messageReceived.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Test passed
	case <-ctx.Done():
		t.Fatal("Timed out waiting for StopRecognition message")
	}
}

func TestSendAudio(t *testing.T) {
	var messageReceived sync.WaitGroup
	messageReceived.Add(1)

	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Read AddAudio message
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("Failed to read message: %v", err)
			return
		}

		var message RealTimeMessage
		if err := json.Unmarshal(data, &message); err != nil {
			t.Errorf("Failed to unmarshal message: %v", err)
			return
		}

		if message.Message != "AddAudio" {
			t.Errorf("Expected message type 'AddAudio', got %s", message.Message)
		}

		if message.Format != "wav" {
			t.Errorf("Expected format 'wav', got %s", message.Format)
		}

		if message.Audio != "test audio data" {
			t.Errorf("Expected audio data 'test audio data', got %s", message.Audio)
		}

		messageReceived.Done()
	})
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Send audio
	err = client.SendAudio([]byte("test audio data"), "wav")
	if err != nil {
		t.Fatalf("Failed to send audio: %v", err)
	}

	// Wait for message to be received and validated
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		messageReceived.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Test passed
	case <-ctx.Done():
		t.Fatal("Timed out waiting for AddAudio message")
	}
}

func TestReader(t *testing.T) {
	var messageReceived sync.WaitGroup
	messageReceived.Add(1)

	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Send a test message
		testMessage := RealTimeMessage{
			Message: "RecognitionResult",
			Results: []Result{
				{
					Alternatives: []Alternative{
						{
							Content:    "Hello world",
							Confidence: 0.95,
						},
					},
					Final:     true,
					StartTime: 0.0,
					EndTime:   1.0,
				},
			},
		}

		data, err := json.Marshal(testMessage)
		if err != nil {
			t.Errorf("Failed to marshal test message: %v", err)
			return
		}

		err = conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			t.Errorf("Failed to write test message: %v", err)
			return
		}

		// Keep the connection open until the test is done
		messageReceived.Wait()
	})
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Set callback to capture received message
	var receivedMessage RealTimeMessage
	var callbackCalled sync.WaitGroup
	callbackCalled.Add(1)

	client.SetCallback(func(message RealTimeMessage) {
		receivedMessage = message
		callbackCalled.Done()
	})

	// Connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Wait for callback to be called
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		callbackCalled.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Signal to the server that we're done
		messageReceived.Done()

		// Verify the received message
		if receivedMessage.Message != "RecognitionResult" {
			t.Errorf("Expected message type 'RecognitionResult', got %s", receivedMessage.Message)
		}

		if len(receivedMessage.Results) != 1 {
			t.Fatalf("Expected 1 result, got %d", len(receivedMessage.Results))
		}

		if !receivedMessage.Results[0].Final {
			t.Error("Expected Final to be true")
		}

		if receivedMessage.Results[0].Alternatives[0].Content != "Hello world" {
			t.Errorf("Expected content 'Hello world', got %s", receivedMessage.Results[0].Alternatives[0].Content)
		}

		if receivedMessage.Results[0].Alternatives[0].Confidence != 0.95 {
			t.Errorf("Expected confidence 0.95, got %f", receivedMessage.Results[0].Alternatives[0].Confidence)
		}

	case <-ctx.Done():
		t.Fatal("Timed out waiting for callback to be called")
	}
}

func TestConnectErrors(t *testing.T) {
	// Test connecting when already connected
	server := mockWebSocketServer(t, func(conn *websocket.Conn) {
		// Keep connection open
		time.Sleep(2 * time.Second)
	})
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "wss" + strings.TrimPrefix(server.URL, "http")

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: wsURL,
		APIKey:  "test-key",
	}
	client := NewRealTimeClient(connection)

	// Connect
	err := client.Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Try connecting again
	err = client.Connect()
	if err == nil {
		t.Fatal("Expected an error when connecting while already connected")
	}

	// Test connecting to invalid URL
	client2 := NewRealTimeClient(models.ConnectionSettings{
		BaseURL: "https://invalid-url",
		APIKey:  "test-key",
	})

	err = client2.Connect()
	if err == nil {
		t.Fatal("Expected an error when connecting to invalid URL")
	}
}

func TestSendMessageErrors(t *testing.T) {
	// Test sending without connecting
	client := NewRealTimeClient(models.ConnectionSettings{
		BaseURL: "https://test.api.com",
		APIKey:  "test-key",
	})

	err := client.SendAudio([]byte("test"), "wav")
	if err == nil {
		t.Fatal("Expected an error when sending audio without connecting")
	}

	err = client.StartRecognition()
	if err == nil {
		t.Fatal("Expected an error when starting recognition without connecting")
	}

	err = client.StopRecognition()
	if err == nil {
		t.Fatal("Expected an error when stopping recognition without connecting")
	}
}

// Mock the gorilla/websocket for tests
type mockConn struct {
	*websocket.Conn
	writeMutex sync.Mutex
	closed     bool
}

func (m *mockConn) WriteMessage(messageType int, data []byte) error {
	m.writeMutex.Lock()
	defer m.writeMutex.Unlock()
	if m.closed {
		return websocket.ErrCloseSent
	}
	return nil
}

func (m *mockConn) Close() error {
	m.writeMutex.Lock()
	defer m.writeMutex.Unlock()
	m.closed = true
	return nil
}

func TestDisconnectWithoutConnect(t *testing.T) {
	client := NewRealTimeClient(models.ConnectionSettings{
		BaseURL: "https://test.api.com",
		APIKey:  "test-key",
	})

	// Disconnect without connecting should not error
	err := client.Disconnect()
	if err != nil {
		t.Fatalf("Unexpected error when disconnecting without connecting: %v", err)
	}
}
