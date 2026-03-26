# setfinder

CLI tool to find DJ sets and mixes on SoundCloud and YouTube.

Uses `yt-dlp` as the backend - no API keys required.

## Requirements

- Go 1.23+
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) installed and on PATH

## Build

```bash
make                # build for current platform -> bin/setfinder
make build-windows  # cross-compile for Windows  -> bin/setfinder.exe
make build-linux    # cross-compile for Linux    -> bin/setfinder-linux-amd64
make build-all      # build both platforms
make clean          # remove bin/
make help           # show all targets
```

## Search Strategy

The default search order (mode `all`):

1. Check the artist's SoundCloud profile for sets/mixes
2. Search SoundCloud broadly (other pages, venues, radio shows)
3. Search YouTube as a fallback (with 30min+ duration filtering)

Use `--mode sc` or `--mode yt` to restrict to a single platform.

## Usage

### Single Artist Search

```bash
# Basic search
setfinder search "Eats Everything"

# With SoundCloud profile URL (speeds up search)
setfinder search "Carl Cox" --sc-url https://soundcloud.com/carl-cox

# SoundCloud only
setfinder search "Fisher" --mode sc

# Find up to 5 sets
setfinder search "Tiesto" -n 5

# Find all available sets (unlimited)
setfinder search "Tiesto" -n 0

# Output as JSON
setfinder search "Dom Dolla" --format json

# Save to file
setfinder search "Amelie Lens" -o result.json
```

### Batch Mode (CSV)

```bash
# Process a CSV file
setfinder batch lineup.csv

# Save results
setfinder batch lineup.csv -o results.json

# Use more workers for faster processing
setfinder batch lineup.csv --workers 5
```

CSV format:

```csv
artist,soundcloud_url
Eats Everything,https://soundcloud.com/eatseverything
Carl Cox,https://soundcloud.com/carl-cox
Fisher,
```

The `soundcloud_url` column is optional. Header row is auto-detected and skipped.

### Interactive Mode

```bash
setfinder interactive
# or
setfinder i
```

Type artist names one at a time. Optionally add a SoundCloud URL after a comma:

```
> Eats Everything
> Carl Cox, https://soundcloud.com/carl-cox
> quit
```

## Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--mode` | `all` | Search mode: `sc`, `yt`, `all` |
| `-n, --max` | `1` | Max sets per artist (0 = unlimited) |
| `--format` | `table` | Output format: `table`, `json`, `csv` |
| `-o, --output` | | Write results to file (format auto-detected) |
| `--workers` | `3` | Concurrent workers for batch mode |
| `--delay` | `0s` | Delay between yt-dlp calls |
| `--timeout` | `30s` | Timeout per yt-dlp call |
| `-v, --verbose` | `false` | Show detailed progress |

## How Filtering Works

The tool distinguishes DJ sets from single tracks using keyword analysis:

**Accepted** (strong set signals): "dj set", "live at", "boiler room", "essential mix", "full set", festival/club names, radio show numbers

**Rejected** (track signals): "remix", "extended mix", "radio edit", "bootleg", "official audio", "free download"

For YouTube results, tracks under 30 minutes are also rejected (sets are typically 60min+).

## License

AGPL-3.0
