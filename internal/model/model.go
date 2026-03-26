package model

import (
	"regexp"
	"strings"
)

type SearchMode string

const (
	ModeAll        SearchMode = "all"
	ModeSoundCloud SearchMode = "sc"
	ModeYouTube    SearchMode = "yt"
)

type SearchSource string

const (
	SourceProfile  SearchSource = "sc_profile"
	SourceSCSearch SearchSource = "sc_search"
	SourceYTSearch SearchSource = "yt_search"
)

type Artist struct {
	Name          string `json:"name"`
	SoundCloudURL string `json:"soundcloud_url,omitempty"`
}

type Track struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Duration int    `json:"duration,omitempty"`
}

type SetResult struct {
	Artist   string       `json:"artist"`
	Title    string       `json:"title"`
	URL      string       `json:"url"`
	Source   SearchSource `json:"source"`
	Duration int          `json:"duration,omitempty"`
}

var cleanSuffixes = regexp.MustCompile(`(?i)\s*(ft\.?|feat\.?|&|presents?|B2B)\s.*$`)
var cleanLive = regexp.MustCompile(`(?i)\s*\(Live\)\s*$`)
var cleanBrackets = regexp.MustCompile(`\[.*?\]`)

func CleanArtistName(name string) string {
	name = cleanSuffixes.ReplaceAllString(name, "")
	name = cleanLive.ReplaceAllString(name, "")
	name = cleanBrackets.ReplaceAllString(name, "")
	return strings.TrimSpace(name)
}

func NameMatchesTitle(title, artistName string) bool {
	clean := strings.ToLower(CleanArtistName(artistName))
	titleLower := strings.ToLower(title)

	if strings.Contains(titleLower, clean) {
		return true
	}

	parts := strings.Fields(clean)
	if len(parts) == 1 {
		return strings.Contains(titleLower, parts[0])
	}

	longest := ""
	for _, p := range parts {
		if len(p) > len(longest) {
			longest = p
		}
	}

	if strings.Contains(titleLower, longest) {
		matches := 0
		for _, p := range parts {
			if strings.Contains(titleLower, p) {
				matches++
			}
		}
		return matches >= 2 || len(longest) >= 5
	}

	return false
}
