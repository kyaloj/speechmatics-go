package main

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jsgoecke/speechmatics-go/client"
	"github.com/jsgoecke/speechmatics-go/models"
	"github.com/spf13/cobra"
)

// featuresCmd displays available features and languages from the Speechmatics
// feature discovery endpoint.
var featuresCmd = &cobra.Command{
	Use:   "features",
	Short: "Show available features and languages",
	Long:  "Display available languages, features, and translation pairs from the Speechmatics API.",
	RunE:  runFeatures,
}

func init() {
	rootCmd.AddCommand(featuresCmd)
	featuresCmd.Flags().String("language", "", "Filter results by language code")
}

// runFeatures implements the features command. It retrieves the feature
// discovery data from the Speechmatics API and displays it as a table or JSON.
func runFeatures(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig(flagConfig)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	settings, auth, err := resolveAuth(cfg)
	if err != nil {
		return err
	}

	bc := client.NewBatchClient(settings, auth)

	features, err := bc.GetFeatures(context.Background())
	if err != nil {
		return fmt.Errorf("getting features: %w", err)
	}

	langFilter, _ := cmd.Flags().GetString("language")

	if langFilter != "" {
		features = filterFeaturesByLanguage(features, langFilter)
		if len(features.Batch) == 0 && len(features.Realtime) == 0 {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "No features found for language %q\n", langFilter)
		}
	}

	outputResult(features, func() {
		printFeaturesTable(features)
	})

	return nil
}

// filterFeaturesByLanguage returns a new DiscoveryFeatures containing only the
// specified language from the Batch and Realtime maps.
func filterFeaturesByLanguage(features *models.DiscoveryFeatures, lang string) *models.DiscoveryFeatures {
	filtered := &models.DiscoveryFeatures{
		Batch:    make(map[string]models.LanguageFeatures),
		Realtime: make(map[string]models.LanguageFeatures),
	}

	if lf, ok := features.Batch[lang]; ok {
		filtered.Batch[lang] = lf
	}
	if lf, ok := features.Realtime[lang]; ok {
		filtered.Realtime[lang] = lf
	}

	return filtered
}

// printFeaturesTable prints the features data as a formatted text table with
// columns for LANGUAGE, MODE, DIARIZATION, FEATURES, and TRANSLATIONS.
func printFeaturesTable(features *models.DiscoveryFeatures) {
	headers := []string{"LANGUAGE", "MODE", "DIARIZATION", "FEATURES", "TRANSLATIONS"}
	var rows [][]string

	// Collect batch languages in sorted order.
	batchLangs := make([]string, 0, len(features.Batch))
	for lang := range features.Batch {
		batchLangs = append(batchLangs, lang)
	}
	sort.Strings(batchLangs)

	for _, lang := range batchLangs {
		lf := features.Batch[lang]
		rows = append(rows, []string{
			lang,
			"batch",
			strings.Join(lf.Diarization, ", "),
			strings.Join(lf.Features, ", "),
			strings.Join(lf.TranslationPairs, ", "),
		})
	}

	// Collect realtime languages in sorted order.
	rtLangs := make([]string, 0, len(features.Realtime))
	for lang := range features.Realtime {
		rtLangs = append(rtLangs, lang)
	}
	sort.Strings(rtLangs)

	for _, lang := range rtLangs {
		lf := features.Realtime[lang]
		rows = append(rows, []string{
			lang,
			"realtime",
			strings.Join(lf.Diarization, ", "),
			strings.Join(lf.Features, ", "),
			strings.Join(lf.TranslationPairs, ", "),
		})
	}

	printTable(headers, rows)
}
