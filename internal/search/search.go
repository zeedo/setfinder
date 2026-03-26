package search

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"setfinder/internal/filter"
	"setfinder/internal/model"
	"setfinder/internal/ytdlp"
)

type Options struct {
	Mode       model.SearchMode
	MaxResults int // 0 = unlimited, 1 = best single (default)
	Timeout    time.Duration
	Delay      time.Duration
	Verbose    bool
	Log        io.Writer // stderr for progress messages
	OnResult   func(model.SetResult) // called as each result is found, if set
}

func (o *Options) log(format string, args ...any) {
	if o.Verbose && o.Log != nil {
		fmt.Fprintf(o.Log, format+"\n", args...)
	}
}

func (o *Options) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), o.Timeout)
}

// Search finds DJ sets for an artist using the tiered strategy.
func Search(artist model.Artist, opts Options) []model.SetResult {
	if opts.Timeout == 0 {
		opts.Timeout = ytdlp.DefaultTimeout
	}

	var results []model.SetResult
	seen := make(map[string]bool)
	prevLen := 0

	emit := func() {
		if opts.OnResult != nil {
			for i := prevLen; i < len(results); i++ {
				opts.OnResult(results[i])
			}
		}
		prevLen = len(results)
	}

	done := func() bool {
		return opts.MaxResults > 0 && len(results) >= opts.MaxResults
	}

	if opts.Mode == model.ModeAll || opts.Mode == model.ModeSoundCloud {
		// Tier 1: Check SC profile
		if artist.SoundCloudURL != "" && !done() {
			results = append(results, searchSCProfile(artist, &opts, seen)...)
			emit()
			if done() {
				return results
			}
		}

		// Tier 2: Search SoundCloud
		if !done() {
			results = append(results, searchSC(artist, &opts, seen)...)
			emit()
			if done() {
				return results
			}
		}
	}

	if opts.Mode == model.ModeAll || opts.Mode == model.ModeYouTube {
		// Tier 3: Search YouTube
		if !done() {
			ytResults := searchYT(artist, &opts, seen)
			results = append(results, ytResults...)
			emit()
		}
	}

	return results
}

func searchSCProfile(artist model.Artist, opts *Options, seen map[string]bool) []model.SetResult {
	opts.log("  Checking SC profile: %s", artist.SoundCloudURL)

	ctx, cancel := opts.ctx()
	defer cancel()

	tracks, err := ytdlp.FetchProfile(ctx, artist.SoundCloudURL, 30)
	if err != nil {
		opts.log("  Error fetching profile: %v", err)
		return nil
	}

	return filterAndCollect(tracks, artist.Name, model.SourceProfile, opts, seen)
}

func searchSC(artist model.Artist, opts *Options, seen map[string]bool) []model.SetResult {
	clean := model.CleanArtistName(artist.Name)

	queries := []string{
		clean + " dj set",
		clean + " live set",
		clean + " set",
		clean + " mix",
		clean + " live",
	}

	var results []model.SetResult
	for _, q := range queries {
		opts.log("  Searching SC: %q", q)

		ctx, cancel := opts.ctx()
		tracks, err := ytdlp.SearchSoundCloud(ctx, q, 15)
		cancel()

		if err != nil {
			opts.log("  Error: %v", err)
			continue
		}

		// Only consider tracks that match the artist name
		var relevant []model.Track
		for _, t := range tracks {
			if model.NameMatchesTitle(t.Title, artist.Name) {
				relevant = append(relevant, t)
			}
		}

		found := filterAndCollect(relevant, artist.Name, model.SourceSCSearch, opts, seen)
		results = append(results, found...)

		if opts.MaxResults > 0 && len(results) >= opts.MaxResults {
			return results
		}

		if opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}
	}

	return results
}

func searchYT(artist model.Artist, opts *Options, seen map[string]bool) []model.SetResult {
	clean := model.CleanArtistName(artist.Name)

	queries := []string{
		clean + " dj set",
		clean + " live set festival",
		clean + " boiler room",
		clean + " set 2024 OR 2025 OR 2026",
	}

	var results []model.SetResult
	for _, q := range queries {
		opts.log("  Searching YT: %q", q)

		ctx, cancel := opts.ctx()
		tracks, err := ytdlp.SearchYouTube(ctx, q, 10)
		cancel()

		if err != nil {
			opts.log("  Error: %v", err)
			continue
		}

		for _, t := range tracks {
			if !model.NameMatchesTitle(t.Title, artist.Name) {
				continue
			}

			// For YouTube, accept if it's a strong set signal OR duration >= 30min
			score := filter.Score(t.Title)
			if score >= 1 || t.Duration >= 1800 {
				url := t.URL

				results = append(results, model.SetResult{
					Artist:   artist.Name,
					Title:    t.Title,
					URL:      url,
					Source:   model.SourceYTSearch,
					Duration: t.Duration,
				})

				if opts.MaxResults > 0 && len(results) >= opts.MaxResults {
					return results
				}
			}
		}

		if opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}
	}

	return results
}

func filterAndCollect(tracks []model.Track, artistName string, source model.SearchSource, opts *Options, seen map[string]bool) []model.SetResult {
	var results []model.SetResult

	// First pass: strong set signals
	for _, t := range tracks {
		if filter.IsStrongSet(t.Title) {
			url := resolveURL(t.URL, opts)
			if seen[url] {
				continue
			}
			seen[url] = true

			opts.log("  FOUND [strong]: %s", t.Title)
			results = append(results, model.SetResult{
				Artist:   artistName,
				Title:    t.Title,
				URL:      url,
				Source:   source,
				Duration: t.Duration,
			})
			if opts.MaxResults > 0 && len(results) >= opts.MaxResults {
				return results
			}
		}
	}

	// Second pass: likely mix keywords
	for _, t := range tracks {
		if filter.IsLikelyMix(t.Title) {
			url := resolveURL(t.URL, opts)
			if seen[url] {
				continue
			}
			seen[url] = true

			opts.log("  FOUND [likely]: %s", t.Title)
			results = append(results, model.SetResult{
				Artist:   artistName,
				Title:    t.Title,
				URL:      url,
				Source:   source,
				Duration: t.Duration,
			})
			if opts.MaxResults > 0 && len(results) >= opts.MaxResults {
				return results
			}
		}
	}

	return results
}

func resolveURL(url string, opts *Options) string {
	if !strings.Contains(url, "api.soundcloud.com") {
		return url
	}
	opts.log("  Resolving API URL...")
	ctx, cancel := opts.ctx()
	defer cancel()
	resolved, err := ytdlp.ResolveURL(ctx, url)
	if err != nil {
		opts.log("  Failed to resolve: %v", err)
		return url
	}
	return resolved
}
