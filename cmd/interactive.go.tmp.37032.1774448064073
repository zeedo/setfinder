package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"setfinder/internal/model"
	"setfinder/internal/search"

	"github.com/spf13/cobra"
)

var interactiveCmd = &cobra.Command{
	Use:     "interactive",
	Aliases: []string{"i"},
	Short:   "Interactive mode - prompt for artist names",
	Long: `Enter interactive mode where you can search for artists one at a time.

Type an artist name and press Enter to search. Optionally provide a SoundCloud
URL after a comma: "Artist Name, https://soundcloud.com/artist"

Type "quit" or "exit" to stop.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := searchOpts()
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Println("setfinder interactive mode")
		fmt.Println("Enter artist name (or 'name, sc_url'). Type 'quit' to exit.")
		fmt.Println()

		for {
			fmt.Print("artist> ")
			if !scanner.Scan() {
				break
			}

			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			if line == "quit" || line == "exit" || line == "q" {
				break
			}

			// Parse input: "name" or "name, sc_url"
			artist := model.Artist{}
			parts := strings.SplitN(line, ",", 2)
			artist.Name = strings.TrimSpace(parts[0])
			if len(parts) > 1 {
				url := strings.TrimSpace(parts[1])
				if strings.Contains(url, "soundcloud.com") {
					artist.SoundCloudURL = url
				}
			}

			// Prompt for max results
			fmt.Printf("max results [%d]: ", opts.MaxResults)
			if scanner.Scan() {
				input := strings.TrimSpace(scanner.Text())
				if input != "" {
					if n, err := strconv.Atoi(input); err == nil && n >= 0 {
						opts.MaxResults = n
					}
				}
			}

			fmt.Fprintf(os.Stderr, "Searching for: %s (max: %d)\n", artist.Name, opts.MaxResults)

			count := 0
			opts.OnResult = func(r model.SetResult) {
				count++
				fmt.Printf("  [%d] %s\n      %s\n", count, r.Title, r.URL)
			}

			results := search.Search(artist, opts)

			if len(results) == 0 {
				fmt.Println("No sets found.")
			} else {
				fmt.Printf("\nFound %d result(s) total.\n", len(results))
			}
			fmt.Println()
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
}
