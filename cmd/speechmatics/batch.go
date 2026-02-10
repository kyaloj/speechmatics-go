package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
	"github.com/spf13/cobra"
)

// batchCmd is the parent command for all batch transcription operations.
var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Batch transcription commands",
	Long:  "Submit, monitor, and retrieve batch transcription jobs from the Speechmatics API.",
}

// batchSubmitCmd submits a new batch transcription job. An audio file or
// audio URL must be provided along with the target language. The command
// can optionally wait for completion and retrieve the transcript.
var batchSubmitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Submit a batch transcription job",
	Long:  "Submit an audio file or URL for batch transcription. Use --wait to poll until the job completes and retrieve the transcript.",
	RunE:  runBatchSubmit,
}

// batchStatusCmd retrieves the current status of a batch transcription job.
var batchStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Get the status of a batch job",
	Long:  "Retrieve the current status and metadata for a batch transcription job.",
	RunE:  runBatchStatus,
}

// batchTranscriptCmd retrieves the transcript for a completed batch job.
var batchTranscriptCmd = &cobra.Command{
	Use:   "transcript",
	Short: "Get the transcript for a completed batch job",
	Long:  "Retrieve the transcript for a completed batch transcription job in JSON, text, or SRT format.",
	RunE:  runBatchTranscript,
}

// batchListCmd lists batch transcription jobs.
var batchListCmd = &cobra.Command{
	Use:   "list",
	Short: "List batch transcription jobs",
	Long:  "List batch transcription jobs with optional filtering by limit and creation time.",
	RunE:  runBatchList,
}

// batchDeleteCmd deletes a batch transcription job.
var batchDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a batch transcription job",
	Long:  "Delete a batch transcription job. Use --force to cancel a running job.",
	RunE:  runBatchDelete,
}

func init() {
	rootCmd.AddCommand(batchCmd)
	batchCmd.AddCommand(batchSubmitCmd)
	batchCmd.AddCommand(batchStatusCmd)
	batchCmd.AddCommand(batchTranscriptCmd)
	batchCmd.AddCommand(batchListCmd)
	batchCmd.AddCommand(batchDeleteCmd)

	// Appliance flag available to all batch subcommands.
	batchCmd.PersistentFlags().BoolVar(&flagAppliance, "appliance", false, "Use local appliance mode (no auth, client-generated job IDs)")

	// Submit flags.
	sf := batchSubmitCmd.Flags()
	sf.String("audio-file", "", "Path to the audio file to transcribe")
	sf.String("audio-url", "", "URL of the audio file to transcribe")
	sf.String("language", "", "Language code for transcription (required)")
	sf.Bool("wait", false, "Wait for the job to complete and retrieve the transcript")
	sf.String("format", "json", "Output format for transcript: json, text, or srt")
	sf.Duration("poll-interval", 5*time.Second, "Polling interval when waiting for job completion")
	sf.Duration("timeout", 30*time.Minute, "Maximum time to wait for job completion")
	sf.String("operating-point", "", "Transcription operating point: standard or enhanced")
	sf.String("diarization", "", "Diarization mode (e.g. speaker)")
	sf.String("domain", "", "Specialized language model domain")
	sf.String("output-locale", "", "Output transcript locale")
	sf.StringSlice("additional-vocab", nil, "Additional vocabulary items (word or word:hint1,hint2)")
	sf.Bool("enable-entities", false, "Enable entity recognition")
	sf.Bool("sentiment", false, "Enable sentiment analysis")
	sf.Bool("summarize", false, "Enable transcript summarization")
	sf.Bool("chapters", false, "Enable automatic chapter detection")
	sf.Bool("topics", false, "Enable topic detection")
	sf.String("summary-type", "", "Summary type (e.g. bullets, paragraphs)")
	sf.String("summary-length", "", "Summary length (e.g. brief, detailed)")
	sf.String("summary-content-type", "", "Summary content type (e.g. informative, conversational)")
	sf.StringSlice("topic-list", nil, "List of expected topics for topic detection")
	sf.StringSlice("translate", nil, "Target language codes for translation")
	sf.Bool("audio-events", false, "Enable audio event detection")
	sf.StringSlice("audio-event-types", nil, "Audio event types to detect")
	sf.String("notification-url", "", "Webhook URL for job completion notification")
	sf.String("tracking-title", "", "User-defined title for job tracking")
	sf.String("tracking-reference", "", "User-defined reference for job tracking")
	sf.StringSlice("tracking-tags", nil, "User-defined tags for job tracking")
	sf.StringSlice("fetch-auth-header", nil, "Auth headers for fetching audio from URL")

	_ = batchSubmitCmd.MarkFlagRequired("language")

	// Status flags.
	batchStatusCmd.Flags().String("job-id", "", "Job ID to query (required)")
	_ = batchStatusCmd.MarkFlagRequired("job-id")

	// Transcript flags.
	tf := batchTranscriptCmd.Flags()
	tf.String("job-id", "", "Job ID to retrieve transcript for (required)")
	tf.String("format", "json", "Transcript format: json, text, or srt")
	_ = batchTranscriptCmd.MarkFlagRequired("job-id")

	// List flags.
	lf := batchListCmd.Flags()
	lf.Int("limit", 0, "Maximum number of jobs to return")
	lf.String("created-before", "", "Filter to jobs created before this ISO 8601 timestamp")

	// Delete flags.
	df := batchDeleteCmd.Flags()
	df.String("job-id", "", "Job ID to delete (required)")
	df.Bool("force", false, "Force deletion of a running job")
	_ = batchDeleteCmd.MarkFlagRequired("job-id")
}

// runBatchSubmit implements the batch submit command. It validates inputs,
// builds the job configuration, submits the job, and optionally waits for
// completion before retrieving the transcript.
func runBatchSubmit(cmd *cobra.Command, args []string) error {
	audioFile, _ := cmd.Flags().GetString("audio-file")
	audioURL, _ := cmd.Flags().GetString("audio-url")

	if audioFile == "" && audioURL == "" {
		return fmt.Errorf("either --audio-file or --audio-url must be specified")
	}
	if audioFile != "" && audioURL != "" {
		return fmt.Errorf("only one of --audio-file or --audio-url may be specified")
	}

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	jobConfig, err := buildBatchJobConfig(cmd)
	if err != nil {
		return fmt.Errorf("building job config: %w", err)
	}

	bc := client.NewBatchClient(settings, auth)
	bc.ApplianceMode = flagAppliance

	var jobID string

	if audioFile != "" {
		f, err := os.Open(audioFile) // #nosec G304 -- file path from user-provided CLI flag //nolint:gosec
		if err != nil {
			return fmt.Errorf("opening audio file: %w", err)
		}
		defer func() { _ = f.Close() }()

		filename := filepath.Base(audioFile)
		printVerboseLog("Submitting job with audio file: %s", filename)

		jobID, err = bc.SubmitJob(context.Background(), jobConfig, f, filename)
		if err != nil {
			return fmt.Errorf("submitting job: %w", err)
		}
	} else {
		fetchAuthHeaders, _ := cmd.Flags().GetStringSlice("fetch-auth-header")
		jobConfig.FetchData = &models.FetchData{
			URL:         audioURL,
			AuthHeaders: fetchAuthHeaders,
		}

		printVerboseLog("Submitting job with audio URL: %s", audioURL)

		jobID, err = bc.SubmitJobFromURL(context.Background(), jobConfig)
		if err != nil {
			return fmt.Errorf("submitting job: %w", err)
		}
	}

	if flagQuiet {
		fmt.Println(jobID)
	} else {
		printStatus("Job submitted: %s", jobID)
	}

	wait, _ := cmd.Flags().GetBool("wait")
	if !wait {
		return nil
	}

	pollInterval, _ := cmd.Flags().GetDuration("poll-interval")
	timeout, _ := cmd.Flags().GetDuration("timeout")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	printStatus("Waiting for job %s to complete...", jobID)

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("interrupted while waiting for job %s", jobID)
		case <-timer.C:
			return fmt.Errorf("timed out after %s waiting for job %s", timeout, jobID)
		case <-ticker.C:
			status, err := bc.GetJobStatus(ctx, jobID)
			if err != nil {
				return fmt.Errorf("checking job status: %w", err)
			}

			printVerboseLog("Job %s status: %s", jobID, status.Status)

			switch status.Status {
			case "done":
				printStatus("Job %s completed", jobID)
				return fetchAndOutputTranscript(ctx, bc, jobID, cmd)
			case "rejected":
				return fmt.Errorf("job %s was rejected", jobID)
			case "deleted":
				return fmt.Errorf("job %s was deleted", jobID)
			}
		}
	}
}

// fetchAndOutputTranscript retrieves a transcript in the requested format
// and writes it to stdout.
func fetchAndOutputTranscript(ctx context.Context, bc *client.BatchClient, jobID string, cmd *cobra.Command) error {
	format, _ := cmd.Flags().GetString("format")

	switch format {
	case "text":
		text, err := bc.GetTranscriptionText(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript text: %w", err)
		}
		printFinal(text)
	case "srt":
		srt, err := bc.GetTranscriptionSRT(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript SRT: %w", err)
		}
		printFinal(srt)
	default:
		result, err := bc.GetTranscriptionResult(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript JSON: %w", err)
		}
		if err := outputJSON(result); err != nil {
			return fmt.Errorf("formatting transcript JSON: %w", err)
		}
	}

	return nil
}

// buildBatchJobConfig constructs a BatchJobConfig from the command flags.
// It reads all relevant flags and assembles the nested configuration
// structures expected by the Speechmatics API.
func buildBatchJobConfig(cmd *cobra.Command) (models.BatchJobConfig, error) {
	language, _ := cmd.Flags().GetString("language")
	operatingPoint, _ := cmd.Flags().GetString("operating-point")
	diarization, _ := cmd.Flags().GetString("diarization")
	domain, _ := cmd.Flags().GetString("domain")
	outputLocale, _ := cmd.Flags().GetString("output-locale")
	enableEntities, _ := cmd.Flags().GetBool("enable-entities")
	additionalVocabRaw, _ := cmd.Flags().GetStringSlice("additional-vocab")

	tc := models.TranscriptionConfig{
		Language:       language,
		OperatingPoint: operatingPoint,
		Diarization:    diarization,
		Domain:         domain,
		OutputLocale:   outputLocale,
		EnableEntities: enableEntities,
	}

	if len(additionalVocabRaw) > 0 {
		vocab, err := parseAdditionalVocab(additionalVocabRaw)
		if err != nil {
			return models.BatchJobConfig{}, err
		}
		tc.AdditionalVocab = vocab
	}

	config := models.BatchJobConfig{
		Type:                "transcription",
		TranscriptionConfig: tc,
	}

	// Sentiment analysis.
	sentiment, _ := cmd.Flags().GetBool("sentiment")
	if sentiment {
		config.SentimentAnalysisConfig = &models.SentimentAnalysisConfig{}
	}

	// Summarization.
	summarize, _ := cmd.Flags().GetBool("summarize")
	if summarize {
		summaryType, _ := cmd.Flags().GetString("summary-type")
		summaryLength, _ := cmd.Flags().GetString("summary-length")
		summaryContentType, _ := cmd.Flags().GetString("summary-content-type")
		config.SummarizationConfig = &models.SummarizationConfig{
			SummaryType: summaryType,
			SummaryLength: summaryLength,
			ContentType:   summaryContentType,
		}
	}

	// Auto chapters.
	chapters, _ := cmd.Flags().GetBool("chapters")
	if chapters {
		config.AutoChaptersConfig = &models.AutoChaptersConfig{}
	}

	// Topic detection.
	topics, _ := cmd.Flags().GetBool("topics")
	if topics {
		topicList, _ := cmd.Flags().GetStringSlice("topic-list")
		config.TopicDetectionConfig = &models.TopicDetectionConfig{
			Topics: topicList,
		}
	}

	// Translation.
	translateLangs, _ := cmd.Flags().GetStringSlice("translate")
	if len(translateLangs) > 0 {
		config.TranslationConfig = &models.TranslationConfig{
			TargetLanguages: translateLangs,
		}
	}

	// Audio events.
	audioEvents, _ := cmd.Flags().GetBool("audio-events")
	if audioEvents {
		audioEventTypes, _ := cmd.Flags().GetStringSlice("audio-event-types")
		config.AudioEventsConfig = &models.AudioEventsConfig{
			Types: audioEventTypes,
		}
	}

	// Notification.
	notificationURL, _ := cmd.Flags().GetString("notification-url")
	if notificationURL != "" {
		config.NotificationConfig = []models.NotificationEntry{
			{URL: notificationURL},
		}
	}

	// Tracking.
	trackingTitle, _ := cmd.Flags().GetString("tracking-title")
	trackingRef, _ := cmd.Flags().GetString("tracking-reference")
	trackingTags, _ := cmd.Flags().GetStringSlice("tracking-tags")
	if trackingTitle != "" || trackingRef != "" || len(trackingTags) > 0 {
		config.Tracking = &models.Tracking{
			Title:     trackingTitle,
			Reference: trackingRef,
			Tags:      trackingTags,
		}
	}

	return config, nil
}

// parseAdditionalVocab parses additional vocabulary strings into
// AdditionalVocabItem values. Each string is either a plain word
// ("word") or a word with phonetic hints ("word:hint1,hint2").
func parseAdditionalVocab(raw []string) ([]models.AdditionalVocabItem, error) {
	items := make([]models.AdditionalVocabItem, 0, len(raw))
	for _, entry := range raw {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		parts := strings.SplitN(entry, ":", 2)
		item := models.AdditionalVocabItem{
			Content: strings.TrimSpace(parts[0]),
		}

		if len(parts) == 2 {
			hints := strings.Split(parts[1], ",")
			for _, h := range hints {
				h = strings.TrimSpace(h)
				if h != "" {
					item.SoundsLike = append(item.SoundsLike, h)
				}
			}
		}

		items = append(items, item)
	}
	return items, nil
}

// runBatchStatus implements the batch status command. It retrieves and
// displays the current status of a batch transcription job.
func runBatchStatus(cmd *cobra.Command, args []string) error {
	jobID, _ := cmd.Flags().GetString("job-id")

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	bc := client.NewBatchClient(settings, auth)

	status, err := bc.GetJobStatus(context.Background(), jobID)
	if err != nil {
		return fmt.Errorf("getting job status: %w", err)
	}

	outputResult(status, func() {
		headers := []string{"ID", "STATUS", "CREATED", "DATA NAME", "DURATION"}
		rows := [][]string{
			{
				status.ID,
				status.Status,
				status.CreatedAt,
				status.DataName,
				fmt.Sprintf("%.1f", status.Duration),
			},
		}
		printTable(headers, rows)
	})

	return nil
}

// runBatchTranscript implements the batch transcript command. It retrieves
// the transcript for a completed job in the requested format.
func runBatchTranscript(cmd *cobra.Command, args []string) error {
	jobID, _ := cmd.Flags().GetString("job-id")
	format, _ := cmd.Flags().GetString("format")

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	bc := client.NewBatchClient(settings, auth)
	ctx := context.Background()

	switch format {
	case "text":
		text, err := bc.GetTranscriptionText(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript text: %w", err)
		}
		printFinal(text)
	case "srt":
		srt, err := bc.GetTranscriptionSRT(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript SRT: %w", err)
		}
		printFinal(srt)
	default:
		result, err := bc.GetTranscriptionResult(ctx, jobID)
		if err != nil {
			return fmt.Errorf("getting transcript JSON: %w", err)
		}
		if err := outputJSON(result); err != nil {
			return fmt.Errorf("formatting transcript JSON: %w", err)
		}
	}

	return nil
}

// runBatchList implements the batch list command. It retrieves and displays
// a list of batch transcription jobs with optional filtering.
func runBatchList(cmd *cobra.Command, args []string) error {
	limit, _ := cmd.Flags().GetInt("limit")
	createdBefore, _ := cmd.Flags().GetString("created-before")

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	bc := client.NewBatchClient(settings, auth)

	jobs, err := bc.ListJobs(context.Background(), limit, createdBefore)
	if err != nil {
		return fmt.Errorf("listing jobs: %w", err)
	}

	outputResult(jobs, func() {
		headers := []string{"ID", "STATUS", "CREATED", "DATA NAME", "DURATION"}
		rows := make([][]string, 0, len(jobs))
		for _, j := range jobs {
			rows = append(rows, []string{
				j.ID,
				j.Status,
				j.CreatedAt,
				j.DataName,
				fmt.Sprintf("%.1f", j.Duration),
			})
		}
		printTable(headers, rows)
	})

	return nil
}

// runBatchDelete implements the batch delete command. It deletes the
// specified batch transcription job and prints a confirmation message.
func runBatchDelete(cmd *cobra.Command, args []string) error {
	jobID, _ := cmd.Flags().GetString("job-id")
	force, _ := cmd.Flags().GetBool("force")

	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	bc := client.NewBatchClient(settings, auth)

	if err := bc.DeleteJob(context.Background(), jobID, force); err != nil {
		return fmt.Errorf("deleting job: %w", err)
	}

	if flagQuiet {
		fmt.Println(jobID)
	} else {
		printStatus("Job %s deleted", jobID)
	}

	return nil
}
