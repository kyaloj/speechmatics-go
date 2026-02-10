package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
	"github.com/spf13/cobra"
)

// rtCmd is the parent command for real-time transcription operations.
var rtCmd = &cobra.Command{
	Use:   "rt",
	Short: "Real-time transcription commands",
	Long:  "Commands for real-time streaming transcription via the Speechmatics WebSocket API.",
}

// rtTranscribeCmd streams audio to the Speechmatics real-time API and prints
// transcript results as they arrive. It reads audio from a file or stdin,
// sends it in chunks over a WebSocket connection, and outputs final and
// (optionally) partial transcripts.
var rtTranscribeCmd = &cobra.Command{
	Use:   "transcribe",
	Short: "Stream audio for real-time transcription",
	Long: `Stream audio to the Speechmatics real-time API for live transcription.

Audio is read from a file (--audio-file) or stdin and sent in chunks over
a WebSocket connection. Transcript results are printed as they arrive.

Examples:
  # Transcribe a raw PCM file
  speechmatics rt transcribe --audio-file recording.raw --language en --encoding pcm_s16le --sample-rate 16000

  # Pipe audio from ffmpeg
  ffmpeg -i video.mp4 -f s16le -ar 16000 -ac 1 - | speechmatics rt transcribe --language en --encoding pcm_s16le --sample-rate 16000

  # Transcribe a WAV file with partials
  speechmatics rt transcribe --audio-file recording.wav --language en --audio-type file --partials`,
	RunE: runRTTranscribe,
}

// runRTTranscribe implements the rt transcribe command. It validates flags,
// establishes a WebSocket connection, streams audio data, and waits for
// the server to finish processing.
func runRTTranscribe(cmd *cobra.Command, args []string) error {
	// Validate required flags.
	language, _ := cmd.Flags().GetString("language")
	if language == "" {
		return fmt.Errorf("--language is required")
	}

	audioType, _ := cmd.Flags().GetString("audio-type")
	encoding, _ := cmd.Flags().GetString("encoding")
	sampleRate, _ := cmd.Flags().GetInt("sample-rate")

	if audioType == "raw" {
		if encoding == "" {
			return fmt.Errorf("--encoding is required when --audio-type is \"raw\"")
		}
		if sampleRate == 0 {
			return fmt.Errorf("--sample-rate is required when --audio-type is \"raw\"")
		}
	}

	// Load config and resolve auth.
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return fmt.Errorf("resolving auth: %w", err)
	}

	// Create the real-time client.
	rtc := client.NewRealTimeClient(settings, auth)

	// Register callbacks.
	showPartials, _ := cmd.Flags().GetBool("partials")

	rtc.OnTranscript(func(msg models.TranscriptMessage) {
		text := extractTranscript(msg)
		if text != "" {
			printFinal(text)
		}
	})

	rtc.OnPartialTranscript(func(msg models.TranscriptMessage) {
		if !showPartials {
			return
		}
		text := extractTranscript(msg)
		if text != "" {
			printPartial(text)
		}
	})

	rtc.OnTranslation(func(msg models.TranslationMessage) {
		var parts []string
		for _, seg := range msg.Results {
			if seg.Content != "" {
				parts = append(parts, seg.Content)
			}
		}
		if len(parts) > 0 {
			printFinal(fmt.Sprintf("[%s] %s", msg.Language, strings.Join(parts, " ")))
		}
	})

	rtc.OnPartialTranslation(func(msg models.TranslationMessage) {
		if !showPartials {
			return
		}
		var parts []string
		for _, seg := range msg.Results {
			if seg.Content != "" {
				parts = append(parts, seg.Content)
			}
		}
		if len(parts) > 0 {
			printPartial(fmt.Sprintf("[%s] %s", msg.Language, strings.Join(parts, " ")))
		}
	})

	rtc.OnError(func(msg models.ErrorMessage) {
		fmt.Fprintf(os.Stderr, "Error: %s - %s\n", msg.Type, msg.Reason)
	})

	rtc.OnWarning(func(msg models.WarningMessage) {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", msg.Reason)
	})

	rtc.OnInfo(func(msg models.InfoMessage) {
		printVerboseLog("Info: %s", msg.Type)
	})

	rtc.OnAudioEventStarted(func(msg models.AudioEventMessage) {
		printVerboseLog("Audio event started: %s", msg.Event.Type)
	})

	rtc.OnAudioEventEnded(func(msg models.AudioEventMessage) {
		printVerboseLog("Audio event ended: %s", msg.Event.Type)
	})

	rtc.OnUnknownMessage(func(msgType string, _ []byte) {
		printVerboseLog("Unknown message: %s", msgType)
	})

	rtc.OnEndOfTranscript(func(_ models.EndOfTranscriptMessage) {
		// No action needed; WaitForEndOfTranscript handles synchronization.
	})

	// Connect to the WebSocket.
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	printStatus("Connecting to %s...", settings.RealtimeURL)
	if err := rtc.Connect(ctx); err != nil {
		return fmt.Errorf("connecting to real-time API: %w", err)
	}

	// Build audio format and transcription config from flags.
	audioFormat := models.AudioFormat{
		Type:       audioType,
		Encoding:   encoding,
		SampleRate: sampleRate,
	}

	rtConfig := buildRTConfig(cmd)
	rtConfig.Language = language

	// Start recognition.
	printStatus("Starting recognition (language=%s)...", language)
	if err := rtc.StartRecognition(ctx, audioFormat, rtConfig); err != nil {
		_ = rtc.Close()
		return fmt.Errorf("starting recognition: %w", err)
	}

	// Determine audio source.
	var audioReader io.Reader
	audioFile, _ := cmd.Flags().GetString("audio-file")
	if audioFile != "" {
		f, err := os.Open(audioFile) // #nosec G304 -- file path from user-provided CLI flag //nolint:gosec
		if err != nil {
			_ = rtc.Close()
			return fmt.Errorf("opening audio file: %w", err)
		}
		defer func() { _ = f.Close() }()
		audioReader = f
		printStatus("Streaming audio from %s...", audioFile)
	} else {
		audioReader = os.Stdin
		printStatus("Streaming audio from stdin...")
	}

	// Set up SIGINT handler for graceful shutdown.
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Stream audio in a goroutine.
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	streamDone := make(chan error, 1)

	go func() {
		buf := make([]byte, chunkSize)
		for {
			select {
			case <-sigCtx.Done():
				streamDone <- nil
				return
			default:
			}

			n, readErr := audioReader.Read(buf)
			if n > 0 {
				if sendErr := rtc.SendAudio(buf[:n]); sendErr != nil {
					streamDone <- fmt.Errorf("sending audio: %w", sendErr)
					return
				}
			}
			if readErr != nil {
				if readErr == io.EOF {
					streamDone <- nil
					return
				}
				streamDone <- fmt.Errorf("reading audio: %w", readErr)
				return
			}
		}
	}()

	// Wait for streaming to complete.
	if err := <-streamDone; err != nil {
		_ = rtc.Close()
		return err
	}

	// Signal end of audio stream.
	printVerboseLog("Sending EndOfStream...")
	if err := rtc.SendEndOfStream(); err != nil {
		_ = rtc.Close()
		return fmt.Errorf("sending end of stream: %w", err)
	}

	// Wait for the server to finish processing with a timeout.
	waitCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rtc.WaitForEndOfTranscript(waitCtx); err != nil {
		printVerboseLog("Timed out waiting for EndOfTranscript: %v", err)
	}

	// Close the connection.
	if err := rtc.Close(); err != nil {
		printVerboseLog("Error closing connection: %v", err)
	}

	printStatus("Session complete")
	return nil
}

// buildRTConfig constructs an RTTranscriptionConfig from the command flags.
// The language field is NOT set here; the caller is responsible for setting it.
func buildRTConfig(cmd *cobra.Command) models.RTTranscriptionConfig {
	config := models.RTTranscriptionConfig{}

	if v, _ := cmd.Flags().GetString("operating-point"); v != "" {
		config.OperatingPoint = v
	}
	if v, _ := cmd.Flags().GetString("diarization"); v != "" {
		config.Diarization = v
	}
	if v, _ := cmd.Flags().GetString("domain"); v != "" {
		config.Domain = v
	}
	if v, _ := cmd.Flags().GetString("output-locale"); v != "" {
		config.OutputLocale = v
	}
	if v, _ := cmd.Flags().GetFloat64("max-delay"); v != 0 {
		config.MaxDelay = v
	}
	if v, _ := cmd.Flags().GetString("max-delay-mode"); v != "" {
		config.MaxDelayMode = v
	}
	if v, _ := cmd.Flags().GetBool("partials"); v {
		config.EnablePartials = true
	}
	if v, _ := cmd.Flags().GetBool("enable-entities"); v {
		config.EnableEntities = true
	}

	// Parse additional vocabulary: "word" or "word:hint1,hint2".
	if vocabItems, _ := cmd.Flags().GetStringSlice("additional-vocab"); len(vocabItems) > 0 {
		for _, item := range vocabItems {
			parts := strings.SplitN(item, ":", 2)
			vocab := models.AdditionalVocabItem{Content: parts[0]}
			if len(parts) == 2 && parts[1] != "" {
				vocab.SoundsLike = strings.Split(parts[1], ",")
			}
			config.AdditionalVocab = append(config.AdditionalVocab, vocab)
		}
	}

	// Translation config.
	if langs, _ := cmd.Flags().GetStringSlice("translate"); len(langs) > 0 {
		config.TranslationConfig = &models.TranslationConfig{
			TargetLanguages: langs,
		}
	}

	// Audio events config.
	if audioEvents, _ := cmd.Flags().GetBool("audio-events"); audioEvents {
		aec := &models.AudioEventsConfig{}
		if types, _ := cmd.Flags().GetStringSlice("audio-event-types"); len(types) > 0 {
			aec.Types = types
		}
		config.AudioEventsConfig = aec
	}

	// Conversation config for end-of-utterance silence trigger.
	if v, _ := cmd.Flags().GetFloat64("end-of-utterance-silence"); v > 0 {
		config.ConversationConfig = &models.ConversationConfig{
			EndOfUtteranceSilenceTrigger: v,
		}
	}

	return config
}

// extractTranscript builds a transcript string from a TranscriptMessage.
// It joins the Content of the first Alternative from each ResultItem. If no
// alternatives are found, it falls back to the message's Transcript field.
func extractTranscript(msg models.TranscriptMessage) string {
	var parts []string
	for _, result := range msg.Results {
		if len(result.Alternatives) > 0 && result.Alternatives[0].Content != "" {
			parts = append(parts, result.Alternatives[0].Content)
		}
	}
	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}
	return msg.Transcript
}

func init() {
	// Add rt command to root.
	rootCmd.AddCommand(rtCmd)

	// Add transcribe subcommand to rt.
	rtCmd.AddCommand(rtTranscribeCmd)

	// Register flags for rt transcribe.
	f := rtTranscribeCmd.Flags()

	// Audio source flags.
	f.String("audio-file", "", "Path to audio file (reads from stdin if omitted)")
	f.String("language", "", "BCP-47 language code for transcription (required)")
	f.String("encoding", "", "Audio encoding for raw audio (e.g. pcm_s16le, pcm_f32le)")
	f.Int("sample-rate", 0, "Sample rate in Hz for raw audio (e.g. 16000, 44100)")
	f.String("audio-type", "raw", "Audio format type: raw or file")
	f.Int("chunk-size", 8192, "Size in bytes of each audio chunk sent to the server")

	// Transcription flags.
	f.Bool("partials", false, "Show partial transcript results as they arrive")
	f.String("operating-point", "", "Transcription accuracy: standard or enhanced")
	f.String("diarization", "", "Diarization mode (e.g. speaker)")
	f.String("domain", "", "Domain-specific language model (e.g. finance)")
	f.String("output-locale", "", "Output locale for transcript formatting (e.g. en-US)")
	f.Float64("max-delay", 0, "Maximum delay in seconds before producing a result")
	f.String("max-delay-mode", "", "Max delay mode: fixed or flexible")
	f.Bool("enable-entities", false, "Enable entity recognition in the transcript")
	f.StringSlice("additional-vocab", nil, "Custom vocabulary items (word or word:hint1,hint2)")

	// Translation flags.
	f.StringSlice("translate", nil, "Target language codes for translation (e.g. es,fr)")

	// Audio events flags.
	f.Bool("audio-events", false, "Enable audio event detection")
	f.StringSlice("audio-event-types", nil, "Audio event types to detect (e.g. laughter,music)")

	// Conversation flags.
	f.Float64("end-of-utterance-silence", 0, "Silence duration in seconds to trigger end of utterance")
}
