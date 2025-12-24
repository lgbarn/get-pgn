# get-pgn

Command-line tools for downloading chess games in PGN format from [Chess.com](https://www.chess.com) and [Lichess.org](https://lichess.org).

## Overview

This repository contains two CLI utilities:

- **`get-pgn`** - Download games from Chess.com
- **`get-li-pgn`** - Download games from Lichess.org

Both tools are written in Go and compile to standalone binaries for Windows, Linux, and macOS (Intel and Apple Silicon).

## Features

### get-pgn (Chess.com)

- Download all games or specify number of months
- Output in PGN or JSON format
- Save to individual monthly files or a single combined file
- Download result tracking (reports success/failure counts)
- Proper User-Agent header compliance with Chess.com API
- Rate limit handling (HTTP 429)
- Input validation to prevent path traversal attacks

### get-li-pgn (Lichess.org)

- Comprehensive filtering options:
  - Maximum number of games
  - Date range (since/until)
  - Specific opponent
  - Rated or casual games
  - Game type (bullet, blitz, rapid, classical, chess960, etc.)
  - Player color (white/black)
  - Only analyzed games
- PGN content options:
  - Include clock times
  - Include engine evaluations
  - Include opening names
  - Sort order (ascending/descending by date)
- Secure API token management via 1Password or environment variable
- Token caching (1Password CLI called only once per session)
- Progress indicator during download
- Rate limit handling per Lichess API guidelines

## Installation

### Prerequisites

- [Go 1.21+](https://golang.org/dl/)
- [just](https://just.systems/) command runner

```bash
# Install just
# macOS
brew install just

# Linux (Debian/Ubuntu)
sudo apt install just

# Or via cargo
cargo install just
```

### From Source

```bash
# Clone the repository
git clone https://github.com/lgbarn/get-pgn.git
cd get-pgn

# Build all binaries (12 total: Windows, Linux, macOS × amd64, arm64)
just build

# Binaries are created in ./bin/
ls bin/
# get-pgn-darwin-amd64      get-li-pgn-darwin-amd64
# get-pgn-darwin-arm64      get-li-pgn-darwin-arm64
# get-pgn-linux-amd64       get-li-pgn-linux-amd64
# get-pgn-linux-arm64       get-li-pgn-linux-arm64
# get-pgn-windows-amd64.exe get-li-pgn-windows-amd64.exe
# get-pgn-windows-arm64.exe get-li-pgn-windows-arm64.exe

# Build for current platform only (faster)
just build-local
```

### Manual Installation

Copy the appropriate binary for your platform to a directory in your `$PATH`:

```bash
# macOS - Intel
cp bin/get-pgn-darwin-amd64 /usr/local/bin/get-pgn
cp bin/get-li-pgn-darwin-amd64 /usr/local/bin/get-li-pgn

# macOS - Apple Silicon (M1/M2/M3/M4)
cp bin/get-pgn-darwin-arm64 /usr/local/bin/get-pgn
cp bin/get-li-pgn-darwin-arm64 /usr/local/bin/get-li-pgn

# Linux - x86_64
cp bin/get-pgn-linux-amd64 /usr/local/bin/get-pgn
cp bin/get-li-pgn-linux-amd64 /usr/local/bin/get-li-pgn

# Linux - ARM64 (Raspberry Pi, AWS Graviton, etc.)
cp bin/get-pgn-linux-arm64 /usr/local/bin/get-pgn
cp bin/get-li-pgn-linux-arm64 /usr/local/bin/get-li-pgn
```

## Usage

### get-pgn (Chess.com)

```
Usage: get-pgn [options]

Download chess games from chess.com in PGN or JSON format.

Options:
  -p string    Player username to download games for (required)
  -l int       Number of months to download (default: all)
  -s           Save all games to a single file
  -f string    Output format: pgn or json (default "pgn")
  -v           Show version
```

#### Examples

```bash
# Download all games for a player
get-pgn -p magnuscarlsen

# Download last 3 months of games
get-pgn -p magnuscarlsen -l 3

# Save all games to a single file
get-pgn -p magnuscarlsen -s

# Download in JSON format (includes more metadata)
get-pgn -p magnuscarlsen -f json

# Combine options: last 6 months, single file, JSON format
get-pgn -p hikaru -l 6 -s -f json
```

#### Output Files

- **Multiple files (default):** `username_YYYY-MM.pgn` (one per month)
- **Single file (`-s`):** `username.pgn`
- **JSON format (`-f json`):** `.json` extension instead of `.pgn`

### get-li-pgn (Lichess.org)

```
Usage: get-li-pgn [options] -p <username>

Download chess games from lichess.org in PGN format.

Required:
  -p string    Player username to download games for

Filtering options:
  -max int     Maximum number of games to download
  -since date  Download games played after this date (YYYY-MM-DD)
  -until date  Download games played before this date (YYYY-MM-DD)
  -vs string   Only games against this opponent
  -rated bool  Filter: 'true' for rated, 'false' for casual
  -type string Game type: bullet, blitz, rapid, classical, chess960, etc.
  -color str   Only games as: 'white' or 'black'
  -analysed    Only games with computer analysis

PGN content options:
  -clocks      Include clock times in PGN
  -evals       Include engine evaluations in PGN
  -opening     Include opening names in PGN
  -ongoing     Include ongoing games
  -sort string Sort: 'dateAsc' or 'dateDesc'

Other options:
  -v           Show version
```

#### Game Types

Valid values for `-type`:
- `ultraBullet`, `bullet`, `blitz`, `rapid`, `classical`, `correspondence`
- `chess960`, `crazyhouse`, `antichess`, `atomic`, `horde`
- `kingOfTheHill`, `racingKings`, `threeCheck`

#### Examples

```bash
# Download all games for a player
get-li-pgn -p DrNykterstein

# Download last 100 blitz games
get-li-pgn -p DrNykterstein -max 100 -type blitz

# Download games from 2024, rated only
get-li-pgn -p DrNykterstein -since 2024-01-01 -rated true

# Download games against a specific opponent with clocks and evals
get-li-pgn -p DrNykterstein -vs Hikaru -clocks -evals

# Download analyzed rapid games as white, sorted oldest first
get-li-pgn -p DrNykterstein -type rapid -color white -analysed -sort dateAsc

# Download games with full PGN annotations
get-li-pgn -p DrNykterstein -clocks -evals -opening
```

#### Output Files

Games are saved to `username.pgn` in the current directory.

## Authentication

### Chess.com

No authentication required. Chess.com's public API is freely accessible.

### Lichess.org

Lichess requires an API token for downloading games. The tool supports two methods:

#### Option 1: 1Password CLI (Recommended)

If you use [1Password](https://1password.com/) with the [CLI tool](https://developer.1password.com/docs/cli/):

1. Create an item named "Lichess API" in your Private vault
2. Add your API token in the "credential" field
3. The tool will automatically retrieve it via:
   ```
   op://Private/Lichess API/credential
   ```

#### Option 2: Environment Variable

Set the `LICHESS_API_TOKEN` environment variable:

```bash
# Add to your shell profile (~/.bashrc, ~/.zshrc, etc.)
export LICHESS_API_TOKEN="your-api-token-here"

# Or set it for a single command
LICHESS_API_TOKEN="your-token" get-li-pgn -p username
```

#### Getting a Lichess API Token

1. Log in to [lichess.org](https://lichess.org)
2. Go to [https://lichess.org/account/oauth/token](https://lichess.org/account/oauth/token)
3. Create a new personal access token
4. No special scopes are required for downloading games

**Note:** The API token is cached after first retrieval. If using 1Password CLI, it's only called once per session for better performance.

## API Documentation

These tools use the official APIs:

- **Chess.com:** [Published Data API](https://www.chess.com/news/view/published-data-api)
  - Archives endpoint: `https://api.chess.com/pub/player/{username}/games/archives`
  - Monthly games: `https://api.chess.com/pub/player/{username}/games/{YYYY}/{MM}/pgn`

- **Lichess:** [Lichess API](https://lichess.org/api)
  - Export games: `https://lichess.org/api/games/user/{username}`
  - [Full documentation](https://lichess.org/api#tag/Games/operation/apiGamesUser)

## Development

### Project Structure

```
get-pgn/
├── get-pgn/           # Chess.com downloader
│   ├── main.go
│   └── main_test.go
├── get-li-pgn/        # Lichess downloader
│   ├── main.go
│   └── main_test.go
├── bin/               # Compiled binaries (12 total, not tracked in git)
├── justfile           # Build system
└── README.md
```

### Building

```bash
# Build all platforms (12 binaries)
just build

# Build specific tool
just build-get-pgn
just build-get-li-pgn

# Build for current platform only (fast)
just build-local

# Build for specific OS
just build-darwin
just build-linux
just build-windows

# Clean build artifacts
just clean

# Show all available commands
just --list
```

### Testing

```bash
# Run all tests
just test

# Verbose output
just test-verbose

# With race detector
just test-race

# Test specific tool
just test-tool get-pgn
just test-tool get-li-pgn

# Coverage summary
just coverage

# HTML coverage report (opens in browser)
just coverage-html
```

### Test Coverage

Both tools include comprehensive tests for:
- Input validation (player names, dangerous characters)
- URL parsing and construction
- Date parsing
- Game type validation
- API URL building with query parameters
- Edge cases (empty inputs, boundary conditions)

## Rate Limiting

Both APIs implement rate limiting:

- **Chess.com:** Returns HTTP 429 when rate limited. Wait and retry.
- **Lichess:** Returns HTTP 429 when rate limited. Wait a full minute before retrying.

The tools automatically detect rate limiting and display appropriate error messages.

## Security

- Player names are validated to prevent path traversal and injection attacks
- Files are created with restrictive permissions (0600)
- Lichess API tokens are never logged or displayed
- No hardcoded credentials in source code

## Troubleshooting

### "player not found" error

- Verify the username spelling (case-insensitive for Lichess, check exact case for Chess.com)
- Ensure the player has public games

### "rate limited (429)" error

- Wait 1-2 minutes before retrying
- For Lichess, ensure you're using an API token for higher rate limits

### "no API token found" (Lichess)

- Set the `LICHESS_API_TOKEN` environment variable, or
- Configure 1Password CLI with the correct item path

### Slow downloads

- Large game archives can take several minutes
- Lichess has a 10-minute timeout for large requests
- Chess.com has a 2-minute timeout per monthly archive

## License

MIT License - See LICENSE file for details.

## Contributing

Contributions are welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

## Acknowledgments

- [Chess.com](https://www.chess.com) for their public API
- [Lichess.org](https://lichess.org) for their excellent API and open-source platform
