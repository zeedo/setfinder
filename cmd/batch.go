package cmd

import (
	"fmt"
	"os"
	"sync"

	"setfinder/internal/input"
	"setfinder/internal/model"
	"setfinder/internal/output"
	"setfinder/internal/search"

	"github.com/spf13/cobra"
)

var batchCmd = &cobra.Command{
	Use:   "batch <csv-file>",
	Short: "Search for DJ sets for multiple artists from a CSV file",
	Long: `Process a CSV file of artists and find DJ sets for each.

CSV format (header optional):
  artist,soundcloud_url
  Eats Everything,https://soundcloud.com/eatseverything
  Carl Cox,https://soundcloud.com/carl-cox
  Fisher,

Examples:
  setfinder batch lineup.csv
  setfinder batch lineup.csv --output results.json
  setfinder batch lineup.csv --workers 5 --mode sc`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		artists, err := input.ReadCSV(args[0])
		if err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "Loaded %d artists from %s\n", len(artists), args[0])

		opts := searchOpts()
		results := runBatch(artists, opts)

		found := 0
		for _, r := range results {
			if r.URL != "" {
				found++
			}
		}
		fmt.Fprintf(os.Stderr, "\nDone: %d/%d artists found\n\n", found, len(artists))

		// Filter out empty results for output
		var nonEmpty []model.SetResult
		for _, r := range results {
			if r.URL != "" {
				nonEmpty = append(nonEmpty, r)
			}
		}

		format := output.DetectFormat(flagFormat, flagOutput)
		return output.Write(nonEmpty, format, flagOutput)
	},
}

func runBatch(artists []model.Artist, opts search.Options) []model.SetResult {
	type indexedResult struct {
		idx    int
		result model.SetResult
	}

	results := make([]model.SetResult, len(artists))
	jobs := make(chan int, len(artists))
	resCh := make(chan indexedResult, len(artists))

	var wg sync.WaitGroup

	workers := flagWorkers
	if workers < 1 {
		workers = 1
	}
	if workers > len(artists) {
		workers = len(artists)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				artist := artists[idx]
				found := search.Search(artist, opts)

				var best model.SetResult
				if len(found) > 0 {
					best = found[0]
				} else {
					best = model.SetResult{Artist: artist.Name}
				}

				status := "NOT FOUND"
				if best.URL != "" {
					title := best.Title
					if len(title) > 50 {
						title = title[:47] + "..."
					}
					status = fmt.Sprintf("FOUND: %s", title)
				}
				fmt.Fprintf(os.Stderr, "[%d/%d] %s: %s\n", idx+1, len(artists), artist.Name, status)

				resCh <- indexedResult{idx: idx, result: best}
			}
		}()
	}

	for i := range artists {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(resCh)
	}()

	for ir := range resCh {
		results[ir.idx] = ir.result
	}

	return results
}

func init() {
	rootCmd.AddCommand(batchCmd)
}
