package cmd

import (
	"fmt"
	"os"
	"strings"

	"setfinder/internal/model"
	"setfinder/internal/output"
	"setfinder/internal/search"

	"github.com/spf13/cobra"
)

var flagSCURL string

var searchCmd = &cobra.Command{
	Use:   "search <artist name>",
	Short: "Search for DJ sets by a single artist",
	Long: `Search for DJ sets by a single artist.

Examples:
  setfinder search "Eats Everything"
  setfinder search "Carl Cox" --sc-url https://soundcloud.com/carl-cox
  setfinder search "Fisher" --mode sc -n 5
  setfinder search "Tiesto" --format json`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := strings.Join(args, " ")
		artist := model.Artist{
			Name:          name,
			SoundCloudURL: flagSCURL,
		}

		opts := searchOpts()
		fmt.Fprintf(os.Stderr, "Searching for: %s\n", name)

		results := search.Search(artist, opts)

		if len(results) == 0 {
			fmt.Fprintf(os.Stderr, "No sets found for %s\n", name)
			return nil
		}

		fmt.Fprintf(os.Stderr, "Found %d result(s)\n\n", len(results))

		format := output.DetectFormat(flagFormat, flagOutput)
		return output.Write(results, format, flagOutput)
	},
}

func init() {
	searchCmd.Flags().StringVar(&flagSCURL, "sc-url", "", "artist's SoundCloud profile URL")
	rootCmd.AddCommand(searchCmd)
}
