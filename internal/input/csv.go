package input

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"setfinder/internal/model"
)

// ReadCSV reads artists from a CSV file.
// Expected format: artist_name,soundcloud_url (header optional, URL optional).
func ReadCSV(path string) ([]model.Artist, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	// Skip BOM if present
	bom := make([]byte, 3)
	n, _ := f.Read(bom)
	if n < 3 || bom[0] != 0xEF || bom[1] != 0xBB || bom[2] != 0xBF {
		f.Seek(0, io.SeekStart)
	}

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // variable fields
	r.TrimLeadingSpace = true

	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse CSV: %w", err)
	}

	var artists []model.Artist
	for i, rec := range records {
		if len(rec) == 0 {
			continue
		}

		name := strings.TrimSpace(rec[0])
		if name == "" {
			continue
		}

		// Skip header row
		if i == 0 && strings.EqualFold(name, "artist") {
			continue
		}

		a := model.Artist{Name: name}
		if len(rec) > 1 {
			url := strings.TrimSpace(rec[1])
			if strings.Contains(url, "soundcloud.com") {
				a.SoundCloudURL = url
			}
		}

		artists = append(artists, a)
	}

	return artists, nil
}
