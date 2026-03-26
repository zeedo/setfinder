package cmd

import (
	"fmt"
	"os"
	"time"

	"setfinder/internal/model"
	"setfinder/internal/search"
	"setfinder/internal/ytdlp"

	"github.com/spf13/cobra"
)

var (
	flagMode       string
	flagMaxResults int
	flagFormat     string
	flagOutput  string
	flagWorkers int
	flagDelay   time.Duration
	flagTimeout time.Duration
	flagVerbose bool
)

var Version = "dev"

var rootCmd = &cobra.Command{
	Use:     "setfinder",
	Short:   "Find DJ sets and mixes on SoundCloud and YouTube",
	Version: Version,
	Long: `setfinder searches SoundCloud and YouTube for DJ sets/mixes by artist name.

Search strategy (in order):
  1. Check the artist's SoundCloud profile for sets/mixes
  2. Search SoundCloud broadly for sets
  3. Search YouTube as a fallback

Use --mode to limit to a specific platform.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return ytdlp.CheckInstalled()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagMode, "mode", "all", "search mode: sc, yt, all")
	rootCmd.PersistentFlags().IntVarP(&flagMaxResults, "max", "n", 1, "max sets to return per artist (0 = unlimited)")
	rootCmd.PersistentFlags().StringVar(&flagFormat, "format", "", "output format: table, json, csv (auto-detected from --output extension)")
	rootCmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "", "write results to file")
	rootCmd.PersistentFlags().IntVar(&flagWorkers, "workers", 3, "concurrent workers for batch mode")
	rootCmd.PersistentFlags().DurationVar(&flagDelay, "delay", 0, "delay between yt-dlp calls")
	rootCmd.PersistentFlags().DurationVar(&flagTimeout, "timeout", 30*time.Second, "timeout per yt-dlp call")
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "show detailed progress")
}

func searchOpts() search.Options {
	m := model.SearchMode(flagMode)
	switch m {
	case model.ModeSoundCloud, model.ModeYouTube, model.ModeAll:
	default:
		fmt.Fprintf(os.Stderr, "Invalid mode %q, using 'all'\n", flagMode)
		m = model.ModeAll
	}

	return search.Options{
		Mode:       m,
		MaxResults: flagMaxResults,
		Timeout: flagTimeout,
		Delay:   flagDelay,
		Verbose: flagVerbose,
		Log:     os.Stderr,
	}
}
