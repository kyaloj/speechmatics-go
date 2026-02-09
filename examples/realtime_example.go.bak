// Package main contains examples showing how to use the speechmatics-go client library.
// Note: To run this specific example, rename RealtimeExample() to main()
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

// RealtimeExample demonstrates real-time transcription using OAuth-style authentication.
// To run this example independently, rename this function to "main".
func RealtimeExample() {
	// Example configuration for real-time transcription with OAuth-style authentication
	// The API key is exchanged for a Bearer token which is used for subsequent requests
	connectionSettings := models.ConnectionSettings{
		BaseURL: "https://asr.api.speechmatics.com/v2",
		APIKey:  os.Getenv("SPEECHMATICS_API_KEY"), // Get API key from environment variable or set directly
		// Optional: customize auth endpoint if different from default (BaseURL + "/auth/token")
		// AuthURL: "https://custom.auth.endpoint/token",
		// Optional: customize how early to refresh token before expiration (default: 5 minutes)
		TokenRefreshThreshold: 5 * time.Minute,
	}

	fmt.Println("=== Real-time Transcription Example ===")

	// Create real-time client with authentication configuration
	realtimeClient := client.NewRealTimeClient(connectionSettings)

	// Configure transcription
	config := client.RealTimeTranscriptionConfig{
		Language:        "en",
		EnablePartials:  true,
		AdditionalVocab: []string{"real-time", "transcription", "WebSocket"},
	}

	// Set configuration
	realtimeClient.SetConfig(config)

	// Context is not needed for this example with the current API design
	// Authentication is handled internally by the client

	// Set up callback to handle transcription results
	realtimeClient.SetCallback(func(message client.RealTimeMessage) {
		if message.Message == "Error" {
			fmt.Printf("Real-time error: %s\n", message.ID)
		} else if message.Message == "RecognitionResult" {
			for _, result := range message.Results {
				if !result.Final {
					fmt.Printf("Partial: %s\n", result.Alternatives[0].Content)
				} else {
					fmt.Printf("Final: %s\n", result.Alternatives[0].Content)
				}
			}
		}
	})

	// Connect to WebSocket - authentication is handled automatically
	fmt.Println("Connecting to real-time service...")
	err := realtimeClient.Connect()
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer realtimeClient.Disconnect()

	// Start recognition - authentication is handled automatically
	fmt.Println("Starting recognition...")
	err = realtimeClient.StartRecognition()
	if err != nil {
		log.Fatalf("Failed to start recognition: %v", err)
	}

	// Simulate sending audio data (in a real implementation, you would stream actual audio)
	fmt.Println("Sending audio data...")
	audioData := []byte("dummy audio data for demonstration") // Replace with actual audio data
	err = realtimeClient.SendAudio(audioData, "wav")
	if err != nil {
		log.Printf("Failed to send audio: %v", err)
	}

	// Wait for transcription results
	fmt.Println("Waiting for transcription results...")
	time.Sleep(10 * time.Second) // Adjust based on your audio duration

	// Stop recognition - token refreshing is handled automatically if needed
	fmt.Println("Stopping recognition...")
	err = realtimeClient.StopRecognition()
	if err != nil {
		log.Printf("Failed to stop recognition: %v", err)
	}

	fmt.Println("Real-time transcription example completed!")
}

// Example runner:
// func main() {
//     RealtimeExample()
// }
