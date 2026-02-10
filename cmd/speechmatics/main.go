// Package main provides the speechmatics CLI tool for interacting with
// the Speechmatics speech-to-text API.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags.
var version = "dev"

// Global flag values.
var (
	flagAPIKey    string
	flagBatchURL  string
	flagRTURL     string
	flagAuthMode  string
	flagJWTTTL    int
	flagJWTType   string
	flagConfig    string
	flagOutput    string
	flagQuiet     bool
	flagVerbose   bool
	flagAppliance bool
)

// rootCmd is the base command for the speechmatics CLI.
var rootCmd = &cobra.Command{
	Use:     "speechmatics",
	Short:   "Speechmatics speech-to-text CLI",
	Long:    "Command-line interface for the Speechmatics speech-to-text API.\nSupports batch transcription, real-time streaming, and feature discovery.",
	Version: version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// versionCmd prints the CLI version.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the CLI version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("speechmatics version " + version)
	},
}

func init() {
	// Global persistent flags available to all subcommands.
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagAPIKey, "api-key", "", "Speechmatics API key (env: SPEECHMATICS_API_KEY)")
	pf.StringVar(&flagBatchURL, "batch-url", "", "Batch API base URL (env: SPEECHMATICS_BATCH_URL)")
	pf.StringVar(&flagRTURL, "rt-url", "", "Real-time WebSocket URL (env: SPEECHMATICS_RT_URL)")
	pf.StringVar(&flagAuthMode, "auth-mode", "", "Authentication mode: apikey or jwt")
	pf.IntVar(&flagJWTTTL, "jwt-ttl", 0, "JWT token TTL in seconds")
	pf.StringVar(&flagJWTType, "jwt-type", "", "JWT type: batch or rt")
	pf.StringVar(&flagConfig, "config", "", "Config file path (default: ~/.speechmatics/config.yaml)")
	pf.StringVar(&flagOutput, "output", "", "Output format: text or json")
	pf.BoolVar(&flagQuiet, "quiet", false, "Suppress non-essential output")
	pf.BoolVar(&flagVerbose, "verbose", false, "Show debug details")

	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
