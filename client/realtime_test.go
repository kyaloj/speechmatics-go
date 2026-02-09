package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jsgoecke/speechmatics-go/models"
)

// setupMockWSServer creates an httptest server with a WebSocket upgrader and
// returns the server and its ws:// URL. The handler function receives the
// upgraded WebSocket connection for test-specific logic.
func setupMockWSServer(t *testing.T, handler func(conn *websocket.Conn)) (*httptest.Server, string) {
	t.Helper()

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Logf("failed to upgrade WebSocket: %v", err)
			return
		}
		defer conn.Close()
		handler(conn)
	}))

	// Convert http:// to ws:// for the WebSocket URL.
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	return server, wsURL
}

func TestRealTimeClient_Connect(t *testing.T) {
	authHeaderReceived := make(chan string, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		// Keep connection open until server closes.
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	// Wrap the server to capture the auth header.
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	server.Close()

	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaderReceived <- r.Header.Get("Authorization")
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}))
	defer server.Close()
	wsURL = "ws" + strings.TrimPrefix(server.URL, "http")

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	ctx := context.Background()
	err := client.Connect(ctx)
	if err != nil {
		t.Fatalf("Connect() returned error: %v", err)
	}
	defer client.Close()

	select {
	case header := <-authHeaderReceived:
		if header != "Bearer test-token" {
			t.Errorf("expected Authorization header %q, got %q", "Bearer test-token", header)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for auth header")
	}
}

func TestRealTimeClient_Connect_AuthError(t *testing.T) {
	auth := &mockAuth{err: fmt.Errorf("auth failed")}
	settings := ConnectionSettings{RealtimeURL: "ws://localhost:0"}
	client := NewRealTimeClient(settings, auth)

	err := client.Connect(context.Background())
	if err == nil {
		t.Fatal("expected Connect() to return error when auth fails")
	}
	if !strings.Contains(err.Error(), "auth") {
		t.Errorf("expected error to mention auth, got: %v", err)
	}
}

func TestRealTimeClient_StartRecognition(t *testing.T) {
	msgReceived := make(chan []byte, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		msgReceived <- data
		// Keep alive until closed.
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	ctx := context.Background()
	if err := client.Connect(ctx); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	audioFormat := models.AudioFormat{
		Type:       "raw",
		Encoding:   "pcm_f32le",
		SampleRate: 16000,
	}
	config := models.RTTranscriptionConfig{
		Language:       "en",
		OperatingPoint: "enhanced",
		EnablePartials: true,
	}

	if err := client.StartRecognition(ctx, audioFormat, config); err != nil {
		t.Fatalf("StartRecognition() error: %v", err)
	}

	select {
	case data := <-msgReceived:
		var msg models.StartRecognitionMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal StartRecognition message: %v", err)
		}
		if msg.Message != "StartRecognition" {
			t.Errorf("expected message type %q, got %q", "StartRecognition", msg.Message)
		}
		if msg.AudioFormat.Type != "raw" {
			t.Errorf("expected audio_format.type %q, got %q", "raw", msg.AudioFormat.Type)
		}
		if msg.AudioFormat.Encoding != "pcm_f32le" {
			t.Errorf("expected audio_format.encoding %q, got %q", "pcm_f32le", msg.AudioFormat.Encoding)
		}
		if msg.AudioFormat.SampleRate != 16000 {
			t.Errorf("expected audio_format.sample_rate %d, got %d", 16000, msg.AudioFormat.SampleRate)
		}
		if msg.TranscriptionConfig.Language != "en" {
			t.Errorf("expected transcription_config.language %q, got %q", "en", msg.TranscriptionConfig.Language)
		}
		if msg.TranscriptionConfig.OperatingPoint != "enhanced" {
			t.Errorf("expected transcription_config.operating_point %q, got %q", "enhanced", msg.TranscriptionConfig.OperatingPoint)
		}
		if !msg.TranscriptionConfig.EnablePartials {
			t.Error("expected transcription_config.enable_partials to be true")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for StartRecognition message")
	}
}

func TestRealTimeClient_SendAudio_Binary(t *testing.T) {
	type receivedMsg struct {
		msgType int
		data    []byte
	}
	msgCh := make(chan receivedMsg, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		msgCh <- receivedMsg{msgType: mt, data: data}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	audioData := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	if err := client.SendAudio(audioData); err != nil {
		t.Fatalf("SendAudio() error: %v", err)
	}

	select {
	case received := <-msgCh:
		if received.msgType != websocket.BinaryMessage {
			t.Errorf("expected binary message type %d, got %d", websocket.BinaryMessage, received.msgType)
		}
		if len(received.data) != len(audioData) {
			t.Errorf("expected %d bytes, got %d", len(audioData), len(received.data))
		}
		for i, b := range received.data {
			if b != audioData[i] {
				t.Errorf("byte %d: expected 0x%02x, got 0x%02x", i, audioData[i], b)
			}
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for audio data")
	}
}

func TestRealTimeClient_SeqNoIncrement(t *testing.T) {
	// The server just reads and discards messages.
	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	// Send 3 audio chunks.
	for i := 0; i < 3; i++ {
		if err := client.SendAudio([]byte{byte(i)}); err != nil {
			t.Fatalf("SendAudio() chunk %d error: %v", i, err)
		}
	}

	// Verify internal seqNo is 3.
	client.writeMu.Lock()
	seqNo := client.seqNo
	client.writeMu.Unlock()

	if seqNo != 3 {
		t.Errorf("expected seqNo 3, got %d", seqNo)
	}
}

func TestRealTimeClient_SendEndOfStream(t *testing.T) {
	msgReceived := make(chan []byte, 10)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			mt, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if mt == websocket.TextMessage {
				msgReceived <- data
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	// Send 5 audio chunks first.
	for i := 0; i < 5; i++ {
		if err := client.SendAudio([]byte{byte(i)}); err != nil {
			t.Fatalf("SendAudio() error: %v", err)
		}
	}

	if err := client.SendEndOfStream(); err != nil {
		t.Fatalf("SendEndOfStream() error: %v", err)
	}

	select {
	case data := <-msgReceived:
		var msg models.EndOfStreamMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal EndOfStream: %v", err)
		}
		if msg.Message != "EndOfStream" {
			t.Errorf("expected message %q, got %q", "EndOfStream", msg.Message)
		}
		if msg.LastSeqNo != 5 {
			t.Errorf("expected last_seq_no 5, got %d", msg.LastSeqNo)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for EndOfStream message")
	}
}

func TestRealTimeClient_TranscriptCallback(t *testing.T) {
	callbackFired := make(chan models.TranscriptMessage, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		transcriptMsg := `{
			"message": "AddTranscript",
			"format": "2.9",
			"metadata": {"start_time": 0.0, "end_time": 1.5},
			"transcript": "hello world",
			"results": [
				{
					"type": "word",
					"start_time": 0.0,
					"end_time": 0.5,
					"alternatives": [{"content": "hello", "confidence": 0.99}]
				},
				{
					"type": "word",
					"start_time": 0.6,
					"end_time": 1.0,
					"alternatives": [{"content": "world", "confidence": 0.98}]
				}
			]
		}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(transcriptMsg)); err != nil {
			return
		}
		// Keep connection alive.
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	client.OnTranscript(func(msg models.TranscriptMessage) {
		callbackFired <- msg
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	select {
	case msg := <-callbackFired:
		if msg.Message != "AddTranscript" {
			t.Errorf("expected message %q, got %q", "AddTranscript", msg.Message)
		}
		if msg.Transcript != "hello world" {
			t.Errorf("expected transcript %q, got %q", "hello world", msg.Transcript)
		}
		if len(msg.Results) != 2 {
			t.Errorf("expected 2 results, got %d", len(msg.Results))
		}
		if msg.Results[0].Alternatives[0].Content != "hello" {
			t.Errorf("expected first word %q, got %q", "hello", msg.Results[0].Alternatives[0].Content)
		}
		if msg.Metadata.EndTime != 1.5 {
			t.Errorf("expected end_time 1.5, got %f", msg.Metadata.EndTime)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for transcript callback")
	}
}

func TestRealTimeClient_PartialTranscriptCallback(t *testing.T) {
	callbackFired := make(chan models.TranscriptMessage, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		partialMsg := `{
			"message": "AddPartialTranscript",
			"format": "2.9",
			"metadata": {"start_time": 0.0, "end_time": 0.8},
			"transcript": "hel",
			"results": [
				{
					"type": "word",
					"start_time": 0.0,
					"end_time": 0.8,
					"alternatives": [{"content": "hel", "confidence": 0.5}]
				}
			]
		}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(partialMsg)); err != nil {
			return
		}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	client.OnPartialTranscript(func(msg models.TranscriptMessage) {
		callbackFired <- msg
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	select {
	case msg := <-callbackFired:
		if msg.Message != "AddPartialTranscript" {
			t.Errorf("expected message %q, got %q", "AddPartialTranscript", msg.Message)
		}
		if msg.Transcript != "hel" {
			t.Errorf("expected transcript %q, got %q", "hel", msg.Transcript)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for partial transcript callback")
	}
}

func TestRealTimeClient_TranslationCallback(t *testing.T) {
	callbackFired := make(chan models.TranslationMessage, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		translationMsg := `{
			"message": "AddTranslation",
			"format": "2.9",
			"language": "de",
			"results": [
				{"content": "hallo Welt", "start_time": 0.0, "end_time": 1.5}
			]
		}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(translationMsg)); err != nil {
			return
		}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	client.OnTranslation(func(msg models.TranslationMessage) {
		callbackFired <- msg
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	select {
	case msg := <-callbackFired:
		if msg.Message != "AddTranslation" {
			t.Errorf("expected message %q, got %q", "AddTranslation", msg.Message)
		}
		if msg.Language != "de" {
			t.Errorf("expected language %q, got %q", "de", msg.Language)
		}
		if len(msg.Results) != 1 {
			t.Fatalf("expected 1 result, got %d", len(msg.Results))
		}
		if msg.Results[0].Content != "hallo Welt" {
			t.Errorf("expected content %q, got %q", "hallo Welt", msg.Results[0].Content)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for translation callback")
	}
}

func TestRealTimeClient_AllCallbacks(t *testing.T) {
	// Track which callbacks were fired.
	var mu sync.Mutex
	fired := make(map[string]bool)

	markFired := func(name string) {
		mu.Lock()
		fired[name] = true
		mu.Unlock()
	}

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		messages := []string{
			`{"message": "RecognitionStarted", "id": "abc123", "language_pack_info": {"language_description": "English", "word_delimiter": " ", "writing_direction": "left-to-right"}}`,
			`{"message": "AudioAdded", "seq_no": 1}`,
			`{"message": "AddTranscript", "format": "2.9", "metadata": {"start_time": 0.0, "end_time": 1.0}, "transcript": "hello", "results": []}`,
			`{"message": "AddPartialTranscript", "format": "2.9", "metadata": {"start_time": 0.0, "end_time": 0.5}, "transcript": "hel", "results": []}`,
			`{"message": "AddTranslation", "format": "2.9", "language": "fr", "results": []}`,
			`{"message": "AddPartialTranslation", "format": "2.9", "language": "fr", "results": []}`,
			`{"message": "EndOfUtterance", "metadata": {"start_time": 0.0, "end_time": 2.0}}`,
			`{"message": "AudioEventStarted", "event": {"type": "music", "start_time": 3.0, "end_time": 5.0, "confidence": 0.95}}`,
			`{"message": "AudioEventEnded", "event": {"type": "music", "start_time": 3.0, "end_time": 5.0, "confidence": 0.95}}`,
			`{"message": "Info", "type": "recognition_quality", "quality": "good"}`,
			`{"message": "Warning", "type": "duration_limit_exceeded", "reason": "approaching limit", "duration_limit": 120.0}`,
			`{"message": "Error", "type": "invalid_message", "reason": "bad format"}`,
			`{"message": "EndOfTranscript"}`,
		}

		for _, msg := range messages {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
				return
			}
			// Small delay to allow message processing.
			time.Sleep(10 * time.Millisecond)
		}

		// Keep connection alive to allow all messages to be processed.
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	client.OnRecognitionStarted(func(msg models.RecognitionStartedMessage) {
		if msg.ID != "abc123" {
			t.Errorf("RecognitionStarted: expected ID %q, got %q", "abc123", msg.ID)
		}
		markFired("RecognitionStarted")
	})
	client.OnAudioAdded(func(msg models.AudioAddedMessage) {
		if msg.SeqNo != 1 {
			t.Errorf("AudioAdded: expected seq_no 1, got %d", msg.SeqNo)
		}
		markFired("AudioAdded")
	})
	client.OnTranscript(func(msg models.TranscriptMessage) {
		markFired("AddTranscript")
	})
	client.OnPartialTranscript(func(msg models.TranscriptMessage) {
		markFired("AddPartialTranscript")
	})
	client.OnTranslation(func(msg models.TranslationMessage) {
		markFired("AddTranslation")
	})
	client.OnPartialTranslation(func(msg models.TranslationMessage) {
		markFired("AddPartialTranslation")
	})
	client.OnEndOfUtterance(func(msg models.EndOfUtteranceMessage) {
		markFired("EndOfUtterance")
	})
	client.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
		markFired("EndOfTranscript")
	})
	client.OnAudioEventStarted(func(msg models.AudioEventMessage) {
		markFired("AudioEventStarted")
	})
	client.OnAudioEventEnded(func(msg models.AudioEventMessage) {
		markFired("AudioEventEnded")
	})
	client.OnInfo(func(msg models.InfoMessage) {
		if msg.Quality != "good" {
			t.Errorf("Info: expected quality %q, got %q", "good", msg.Quality)
		}
		markFired("Info")
	})
	client.OnWarning(func(msg models.WarningMessage) {
		if msg.DurationLimit != 120.0 {
			t.Errorf("Warning: expected duration_limit 120.0, got %f", msg.DurationLimit)
		}
		markFired("Warning")
	})
	client.OnError(func(msg models.ErrorMessage) {
		if msg.Type != "invalid_message" {
			t.Errorf("Error: expected type %q, got %q", "invalid_message", msg.Type)
		}
		markFired("Error")
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	// Wait for EndOfTranscript to ensure all messages have been processed.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.WaitForEndOfTranscript(ctx); err != nil {
		t.Fatalf("WaitForEndOfTranscript() error: %v", err)
	}

	// Allow a brief moment for any remaining callbacks to complete.
	time.Sleep(50 * time.Millisecond)

	expectedCallbacks := []string{
		"RecognitionStarted",
		"AudioAdded",
		"AddTranscript",
		"AddPartialTranscript",
		"AddTranslation",
		"AddPartialTranslation",
		"EndOfUtterance",
		"EndOfTranscript",
		"AudioEventStarted",
		"AudioEventEnded",
		"Info",
		"Warning",
		"Error",
	}

	mu.Lock()
	defer mu.Unlock()
	for _, name := range expectedCallbacks {
		if !fired[name] {
			t.Errorf("callback %q was not fired", name)
		}
	}
}

func TestRealTimeClient_UnknownMessage(t *testing.T) {
	unknownReceived := make(chan struct {
		msgType string
		data    []byte
	}, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		unknownMsg := `{"message": "SomeFutureMessageType", "data": "test123"}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(unknownMsg)); err != nil {
			return
		}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	client.OnUnknownMessage(func(msgType string, data []byte) {
		unknownReceived <- struct {
			msgType string
			data    []byte
		}{msgType: msgType, data: data}
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	select {
	case received := <-unknownReceived:
		if received.msgType != "SomeFutureMessageType" {
			t.Errorf("expected message type %q, got %q", "SomeFutureMessageType", received.msgType)
		}
		// Verify the raw data contains expected content.
		if !strings.Contains(string(received.data), "test123") {
			t.Errorf("expected raw data to contain %q, got %q", "test123", string(received.data))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for unknown message callback")
	}
}

func TestRealTimeClient_UnknownMessage_NoPanic(t *testing.T) {
	// Verify that receiving an unknown message type without a handler does not panic.
	done := make(chan struct{})

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		unknownMsg := `{"message": "CompletelyUnknownType", "foo": "bar"}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(unknownMsg)); err != nil {
			return
		}
		// Send a known message type after to verify processing continues.
		knownMsg := `{"message": "EndOfTranscript"}`
		time.Sleep(50 * time.Millisecond)
		if err := conn.WriteMessage(websocket.TextMessage, []byte(knownMsg)); err != nil {
			return
		}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	// Deliberately NOT setting OnUnknownMessage handler.
	client.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
		close(done)
	})

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	select {
	case <-done:
		// EndOfTranscript was received, meaning the unknown message did not crash the reader.
	case <-time.After(2 * time.Second):
		t.Fatal("timed out; unknown message may have caused the reader to stop")
	}
}

func TestRealTimeClient_ForceEndOfUtterance(t *testing.T) {
	msgReceived := make(chan []byte, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			mt, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if mt == websocket.TextMessage {
				msgReceived <- data
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	if err := client.ForceEndOfUtterance(context.Background()); err != nil {
		t.Fatalf("ForceEndOfUtterance() error: %v", err)
	}

	select {
	case data := <-msgReceived:
		var msg models.ForceEndOfUtteranceMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal ForceEndOfUtterance: %v", err)
		}
		if msg.Message != "ForceEndOfUtterance" {
			t.Errorf("expected message %q, got %q", "ForceEndOfUtterance", msg.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ForceEndOfUtterance message")
	}
}

func TestRealTimeClient_SetRecognitionConfig(t *testing.T) {
	msgReceived := make(chan []byte, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			mt, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if mt == websocket.TextMessage {
				msgReceived <- data
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	newConfig := models.RTTranscriptionConfig{
		Language:       "fr",
		OperatingPoint: "standard",
		Diarization:    "speaker",
	}

	if err := client.SetRecognitionConfig(context.Background(), newConfig); err != nil {
		t.Fatalf("SetRecognitionConfig() error: %v", err)
	}

	select {
	case data := <-msgReceived:
		var msg models.SetRecognitionConfigMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal SetRecognitionConfig: %v", err)
		}
		if msg.Message != "SetRecognitionConfig" {
			t.Errorf("expected message %q, got %q", "SetRecognitionConfig", msg.Message)
		}
		if msg.TranscriptionConfig.Language != "fr" {
			t.Errorf("expected language %q, got %q", "fr", msg.TranscriptionConfig.Language)
		}
		if msg.TranscriptionConfig.OperatingPoint != "standard" {
			t.Errorf("expected operating_point %q, got %q", "standard", msg.TranscriptionConfig.OperatingPoint)
		}
		if msg.TranscriptionConfig.Diarization != "speaker" {
			t.Errorf("expected diarization %q, got %q", "speaker", msg.TranscriptionConfig.Diarization)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for SetRecognitionConfig message")
	}
}

func TestRealTimeClient_WaitForEndOfTranscript(t *testing.T) {
	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		// Wait a bit before sending EndOfTranscript to simulate processing time.
		time.Sleep(100 * time.Millisecond)
		eotMsg := `{"message": "EndOfTranscript"}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(eotMsg)); err != nil {
			return
		}
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := client.WaitForEndOfTranscript(ctx)
	if err != nil {
		t.Fatalf("WaitForEndOfTranscript() returned error: %v", err)
	}
}

func TestRealTimeClient_WaitForEndOfTranscript_ContextCancel(t *testing.T) {
	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		// Never send EndOfTranscript; keep connection open.
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := client.WaitForEndOfTranscript(ctx)
	if err == nil {
		t.Fatal("expected WaitForEndOfTranscript() to return error on context cancel")
	}
	if err != context.DeadlineExceeded {
		t.Errorf("expected context.DeadlineExceeded, got: %v", err)
	}
}

func TestRealTimeClient_Close(t *testing.T) {
	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}

	// Close should not block indefinitely.
	done := make(chan error, 1)
	go func() {
		done <- client.Close()
	}()

	select {
	case err := <-done:
		// Close may return an error due to the close frame timing; that is acceptable.
		_ = err
	case <-time.After(5 * time.Second):
		t.Fatal("Close() blocked for too long")
	}

	// Verify the reader goroutine has exited.
	select {
	case <-client.readerDone:
		// Reader exited as expected.
	default:
		t.Error("expected readerDone channel to be closed after Close()")
	}
}

func TestRealTimeClient_Close_NilConn(t *testing.T) {
	// Closing a client that was never connected should not panic.
	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: "ws://localhost:0"}
	client := NewRealTimeClient(settings, auth)

	err := client.Close()
	if err != nil {
		t.Errorf("Close() on nil conn returned error: %v", err)
	}
}

func TestRealTimeClient_WriteMutex_Race(t *testing.T) {
	// This test is designed to be run with -race to detect data races
	// in concurrent SendAudio calls.
	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	// Launch multiple goroutines that concurrently send audio.
	var wg sync.WaitGroup
	var errCount int64
	numGoroutines := 10
	chunksPerGoroutine := 5

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < chunksPerGoroutine; j++ {
				data := []byte{byte(id), byte(j)}
				if err := client.SendAudio(data); err != nil {
					atomic.AddInt64(&errCount, 1)
				}
			}
		}(i)
	}

	wg.Wait()

	if errCount > 0 {
		t.Errorf("expected 0 errors from concurrent SendAudio, got %d", errCount)
	}

	// Verify the seqNo reflects all sent chunks.
	client.writeMu.Lock()
	seqNo := client.seqNo
	client.writeMu.Unlock()

	expectedSeqNo := numGoroutines * chunksPerGoroutine
	if seqNo != expectedSeqNo {
		t.Errorf("expected seqNo %d, got %d", expectedSeqNo, seqNo)
	}
}

func TestRealTimeClient_DefaultURL(t *testing.T) {
	// Verify that the default URL is used when settings.RealtimeURL is empty
	// and the env var is not set.
	t.Setenv("SPEECHMATICS_RT_URL", "")

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{}
	client := NewRealTimeClient(settings, auth)

	if client.realtimeURL != DefaultRealtimeURL {
		t.Errorf("expected default URL %q, got %q", DefaultRealtimeURL, client.realtimeURL)
	}
}

func TestRealTimeClient_EnvVarURL(t *testing.T) {
	// Verify that the env var is used when settings.RealtimeURL is empty.
	expectedURL := "wss://custom.rt.speechmatics.com/v2"
	t.Setenv("SPEECHMATICS_RT_URL", expectedURL)

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{}
	client := NewRealTimeClient(settings, auth)

	if client.realtimeURL != expectedURL {
		t.Errorf("expected env var URL %q, got %q", expectedURL, client.realtimeURL)
	}
}

func TestRealTimeClient_SettingsURL_Override(t *testing.T) {
	// Verify that settings.RealtimeURL takes priority over env var.
	t.Setenv("SPEECHMATICS_RT_URL", "wss://env.rt.speechmatics.com/v2")

	expectedURL := "wss://settings.rt.speechmatics.com/v2"
	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: expectedURL}
	client := NewRealTimeClient(settings, auth)

	if client.realtimeURL != expectedURL {
		t.Errorf("expected settings URL %q, got %q", expectedURL, client.realtimeURL)
	}
}

func TestRealTimeClient_StartRecognition_JSONFormat(t *testing.T) {
	// Verify the exact JSON structure matches the Speechmatics API format.
	msgReceived := make(chan []byte, 1)

	server, wsURL := setupMockWSServer(t, func(conn *websocket.Conn) {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		msgReceived <- data
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	})
	defer server.Close()

	auth := &mockAuth{token: "test-token"}
	settings := ConnectionSettings{RealtimeURL: wsURL}
	client := NewRealTimeClient(settings, auth)

	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	defer client.Close()

	audioFormat := models.AudioFormat{
		Type:       "raw",
		Encoding:   "pcm_s16le",
		SampleRate: 44100,
	}
	config := models.RTTranscriptionConfig{
		Language:    "en",
		Diarization: "speaker",
		AdditionalVocab: []models.AdditionalVocabItem{
			{Content: "Speechmatics"},
		},
	}

	if err := client.StartRecognition(context.Background(), audioFormat, config); err != nil {
		t.Fatalf("StartRecognition() error: %v", err)
	}

	select {
	case data := <-msgReceived:
		// Parse as generic JSON to check field names match the API format.
		var raw map[string]interface{}
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatalf("failed to unmarshal JSON: %v", err)
		}

		if raw["message"] != "StartRecognition" {
			t.Errorf("expected message %q, got %v", "StartRecognition", raw["message"])
		}

		af, ok := raw["audio_format"].(map[string]interface{})
		if !ok {
			t.Fatal("expected audio_format to be an object")
		}
		if af["type"] != "raw" {
			t.Errorf("expected audio_format.type %q, got %v", "raw", af["type"])
		}
		if af["encoding"] != "pcm_s16le" {
			t.Errorf("expected audio_format.encoding %q, got %v", "pcm_s16le", af["encoding"])
		}
		if af["sample_rate"] != float64(44100) {
			t.Errorf("expected audio_format.sample_rate 44100, got %v", af["sample_rate"])
		}

		tc, ok := raw["transcription_config"].(map[string]interface{})
		if !ok {
			t.Fatal("expected transcription_config to be an object")
		}
		if tc["language"] != "en" {
			t.Errorf("expected language %q, got %v", "en", tc["language"])
		}
		if tc["diarization"] != "speaker" {
			t.Errorf("expected diarization %q, got %v", "speaker", tc["diarization"])
		}

		vocab, ok := tc["additional_vocab"].([]interface{})
		if !ok {
			t.Fatal("expected additional_vocab to be an array")
		}
		if len(vocab) != 1 {
			t.Fatalf("expected 1 vocab item, got %d", len(vocab))
		}
		vocabItem, ok := vocab[0].(map[string]interface{})
		if !ok {
			t.Fatal("expected vocab item to be an object")
		}
		if vocabItem["content"] != "Speechmatics" {
			t.Errorf("expected vocab content %q, got %v", "Speechmatics", vocabItem["content"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for message")
	}
}
