package client

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jsgoecke/speechmatics-go/models"
)

func TestNewBatchClient(t *testing.T) {
	connection := models.ConnectionSettings{
		BaseURL: "https://test.api.com",
		APIKey:  "test-key",
	}

	client := NewBatchClient(connection)

	if client == nil {
		t.Fatal("NewBatchClient should not return nil")
	}

	if client.settings.BaseURL != connection.BaseURL {
		t.Errorf("Expected BaseURL %s, got %s", connection.BaseURL, client.settings.BaseURL)
	}

	if client.settings.APIKey != connection.APIKey {
		t.Errorf("Expected APIKey %s, got %s", connection.APIKey, client.settings.APIKey)
	}
}

func TestBatchClientSubmitJob(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check method
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		// Check URL path
		expectedPath := "/jobs"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}

		// Check authorization header
		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Bearer test-key"
		if authHeader != expectedAuth {
			t.Errorf("Expected Authorization header %s, got %s", expectedAuth, authHeader)
		}

		// Check content type
		contentType := r.Header.Get("Content-Type")
		if !contains(contentType, "multipart/form-data") {
			t.Errorf("Expected multipart/form-data content type, got %s", contentType)
		}

		// Return mock response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": "test-job-123"}`))
	}))
	defer server.Close()

	// Create temporary audio file
	tmpFile, err := os.CreateTemp("", "test_audio_*.wav")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write some dummy audio data
	dummyAudio := []byte("RIFF\x24\x08\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80>\x00\x00\x00}\x00\x00\x02\x00\x10\x00data\x00\x08\x00\x00")
	if _, err := tmpFile.Write(dummyAudio); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Create client with test server URL
	connection := models.ConnectionSettings{
		BaseURL: server.URL,
		APIKey:  "test-key",
	}
	client := NewBatchClient(connection)

	config := models.BatchTranscriptionConfig{
		Type: "transcription",
		TranscriptionConfig: models.TranscriptionConfig{
			Language: "en",
		},
	}

	// Test successful submission
	jobID, err := client.SubmitJob(tmpFile.Name(), config)
	if err != nil {
		t.Fatalf("SubmitJob failed: %v", err)
	}

	expectedJobID := "test-job-123"
	if jobID != expectedJobID {
		t.Errorf("Expected job ID %s, got %s", expectedJobID, jobID)
	}
}

func TestBatchClientGetJobStatus(t *testing.T) {
	tests := []struct {
		name           string
		jobID          string
		serverResponse string
		statusCode     int
		expectError    bool
		expectedStatus string
	}{
		{
			name:           "successful status retrieval",
			jobID:          "test-job-123",
			serverResponse: `{"id": "test-job-123", "status": "running", "progress": 50}`,
			statusCode:     http.StatusOK,
			expectError:    false,
			expectedStatus: "running",
		},
		{
			name:           "job not found",
			jobID:          "nonexistent-job",
			serverResponse: `{"error": "Job not found"}`,
			statusCode:     http.StatusNotFound,
			expectError:    true,
			expectedStatus: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != "GET" {
					t.Errorf("Expected GET method, got %s", r.Method)
				}

				// Check URL path
				expectedPath := "/jobs/" + tt.jobID
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
				}

				// Check authorization header
				authHeader := r.Header.Get("Authorization")
				expectedAuth := "Bearer test-key"
				if authHeader != expectedAuth {
					t.Errorf("Expected Authorization header %s, got %s", expectedAuth, authHeader)
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			// Create client with test server URL
			connection := models.ConnectionSettings{
				BaseURL: server.URL,
				APIKey:  "test-key",
			}
			client := NewBatchClient(connection)

			// Test status retrieval
			status, err := client.GetJobStatus(tt.jobID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetJobStatus failed: %v", err)
			}

			// Status is now returned directly as a string
			if status != tt.expectedStatus {
				t.Errorf("Expected status %s, got %s", tt.expectedStatus, status)
			}
		})
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}
