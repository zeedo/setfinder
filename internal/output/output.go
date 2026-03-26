package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"setfinder/internal/model"
)

type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatCSV   Format = "csv"
)

// DetectFormat determines format from file extension or explicit format flag.
func DetectFormat(format, outputPath string) Format {
	if format != "" {
		switch strings.ToLower(format) {
		case "json":
			return FormatJSON
		case "csv":
			return FormatCSV
		default:
			return FormatTable
		}
	}
	if outputPath != "" {
		switch strings.ToLower(filepath.Ext(outputPath)) {
		case ".json":
			return FormatJSON
		case ".csv":
			return FormatCSV
		}
	}
	return FormatTable
}

// Write outputs results in the specified format.
func Write(results []model.SetResult, format Format, outputPath string) error {
	var w io.Writer = os.Stdout

	if outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		w = f
	}

	switch format {
	case FormatJSON:
		return writeJSON(w, results)
	case FormatCSV:
		return writeCSV(w, results)
	default:
		return writeTable(w, results)
	}
}

func writeTable(w io.Writer, results []model.SetResult) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ARTIST\tTITLE\tSOURCE\tURL")
	fmt.Fprintln(tw, "------\t-----\t------\t---")
	for _, r := range results {
		title := r.Title
		if len(title) > 60 {
			title = title[:57] + "..."
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Artist, title, r.Source, r.URL)
	}
	return tw.Flush()
}

func writeJSON(w io.Writer, results []model.SetResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(results)
}

func writeCSV(w io.Writer, results []model.SetResult) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"artist", "title", "url", "source", "duration"})
	for _, r := range results {
		dur := ""
		if r.Duration > 0 {
			dur = fmt.Sprintf("%d", r.Duration)
		}
		cw.Write([]string{r.Artist, r.Title, r.URL, string(r.Source), dur})
	}
	cw.Flush()
	return cw.Error()
}
