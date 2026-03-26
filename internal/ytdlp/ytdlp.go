package ytdlp

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"math"
	"strconv"
	"strings"
	"time"

	"setfinder/internal/model"
)

var DefaultTimeout = 30 * time.Second

// CheckInstalled verifies yt-dlp is available on PATH.
func CheckInstalled() error {
	_, err := exec.LookPath("yt-dlp")
	if err != nil {
		return fmt.Errorf("yt-dlp not found on PATH. Install it: pip install yt-dlp")
	}
	return nil
}

func run(ctx context.Context, args ...string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	cmd.Env = append(cmd.Environ(), "PYTHONIOENCODING=utf-8")

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("yt-dlp timed out")
		}
		// yt-dlp may return non-zero even with valid output (e.g., warnings)
		// If we got output, continue processing it
		if len(out) == 0 {
			return nil, fmt.Errorf("yt-dlp error: %w", err)
		}
	}

	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func parseTracks(lines []string) []model.Track {
	var tracks []model.Track
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}
		t := model.Track{
			Title: strings.TrimSpace(parts[0]),
			URL:   strings.TrimSpace(parts[1]),
		}
		if len(parts) >= 3 {
			durStr := strings.TrimSpace(parts[2])
			if durStr != "" && durStr != "NA" && durStr != "None" {
				if f, err := strconv.ParseFloat(durStr, 64); err == nil {
					t.Duration = int(math.Round(f))
				}
			}
		}
		if t.Title != "" && t.URL != "" {
			tracks = append(tracks, t)
		}
	}
	return tracks
}

// FetchProfile lists tracks from a SoundCloud profile URL.
func FetchProfile(ctx context.Context, url string, limit int) ([]model.Track, error) {
	lines, err := run(ctx,
		"--flat-playlist",
		"--print", "%(title)s\t%(url)s\t%(duration)s",
		"--playlist-end", strconv.Itoa(limit),
		url,
	)
	if err != nil {
		return nil, err
	}
	return parseTracks(lines), nil
}

// SearchSoundCloud searches SoundCloud for the given query.
func SearchSoundCloud(ctx context.Context, query string, limit int) ([]model.Track, error) {
	lines, err := run(ctx,
		"--flat-playlist",
		"--print", "%(title)s\t%(url)s\t%(duration)s",
		"--playlist-end", strconv.Itoa(limit),
		fmt.Sprintf("scsearch%d:%s", limit, query),
	)
	if err != nil {
		return nil, err
	}
	return parseTracks(lines), nil
}

// SearchYouTube searches YouTube for the given query.
func SearchYouTube(ctx context.Context, query string, limit int) ([]model.Track, error) {
	lines, err := run(ctx,
		"--flat-playlist",
		"--print", "%(title)s\t%(url)s\t%(duration)s",
		"--playlist-end", strconv.Itoa(limit),
		fmt.Sprintf("ytsearch%d:%s", limit, query),
	)
	if err != nil {
		return nil, err
	}
	return parseTracks(lines), nil
}

// ResolveURL resolves a SoundCloud API URL to a proper webpage URL.
func ResolveURL(ctx context.Context, apiURL string) (string, error) {
	if !strings.Contains(apiURL, "api.soundcloud.com") {
		return apiURL, nil
	}
	lines, err := run(ctx,
		"--print", "%(webpage_url)s",
		"--skip-download",
		apiURL,
	)
	if err != nil {
		return apiURL, err
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "https://soundcloud.com/") {
			return line, nil
		}
	}
	return apiURL, nil
}
