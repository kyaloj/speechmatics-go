// Real-time transcription example for the Speechmatics Go client.
//
// Usage:
//
//	export SPEECHMATICS_API_KEY="your-api-key"
//	go run examples/realtime/main.go --audio-file=/path/to/audio.raw
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
)

func main() {
	var audioFilePath string
	var language string

	flag.StringVar(&audioFilePath, "audio-file", "", "Path to raw PCM audio file (s16le, 16kHz)")
	flag.StringVar(&language, "language", "en", "Language code for transcription")
	flag.Parse()

	if audioFilePath == "" {
		log.Fatal("Error: --audio-file flag is required")
	}

	// Create connection settings (reads from env vars)
	settings := client.ConnectionSettings{}
	settings.Resolve()

	// Create auth provider
	auth := &client.APIKeyAuth{APIKey: settings.APIKey}

	// Create real-time client
	rtc := client.NewRealTimeClient(settings, auth)

	// Register callbacks
	rtc.OnTranscript(func(msg models.TranscriptMessage) {
		fmt.Printf("[Final] %s\n", msg.Transcript)
	})

	rtc.OnPartialTranscript(func(msg models.TranscriptMessage) {
		fmt.Printf("[Partial] %s\n", msg.Transcript)
	})

	rtc.OnTranslation(func(msg models.TranslationMessage) {
		fmt.Printf("[Translation %s] ", msg.Language)
		for _, r := range msg.Results {
			fmt.Print(r.Content)
		}
		fmt.Println()
	})

	rtc.OnError(func(msg models.ErrorMessage) {
		log.Printf("Error: %s - %s\n", msg.Type, msg.Reason)
	})

	rtc.OnInfo(func(msg models.InfoMessage) {
		log.Printf("Info: %s - %s\n", msg.Type, msg.Reason)
	})

	rtc.OnEndOfTranscript(func(msg models.EndOfTranscriptMessage) {
		fmt.Println("\n--- End of Transcript ---")
	})

	// Connect
	ctx := context.Background()
	fmt.Println("Connecting to real-time service...")
	if err := rtc.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer rtc.Close()

	// Start recognition with audio format and config
	audioFormat := models.AudioFormat{
		Type:       "raw",
		Encoding:   "pcm_s16le",
		SampleRate: 16000,
	}

	config := models.RTTranscriptionConfig{
		Language:       language,
		OperatingPoint: "enhanced",
		EnablePartials: true,
		Diarization:    "speaker",
		MaxDelay:       2.0,
	}

	fmt.Println("Starting recognition...")
	if err := rtc.StartRecognition(ctx, audioFormat, config); err != nil {
		log.Fatalf("Failed to start recognition: %v", err)
	}

	// Open and stream audio file
	audioFile, err := os.Open(audioFilePath)
	if err != nil {
		log.Fatalf("Failed to open audio file: %v", err)
	}
	defer audioFile.Close()

	fmt.Println("Streaming audio...")
	buf := make([]byte, 8192)
	for {
		n, err := audioFile.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Failed to read audio: %v", err)
		}

		if err := rtc.SendAudio(buf[:n]); err != nil {
			log.Fatalf("Failed to send audio: %v", err)
		}
	}

	// Signal end of audio
	fmt.Println("Sending end of stream...")
	if err := rtc.SendEndOfStream(); err != nil {
		log.Fatalf("Failed to send end of stream: %v", err)
	}

	// Wait for server to finish processing
	fmt.Println("Waiting for final transcripts...")
	if err := rtc.WaitForEndOfTranscript(ctx); err != nil {
		log.Fatalf("Error waiting for end of transcript: %v", err)
	}
}
