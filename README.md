# get-pgn

Command-line tool for downloading chess games in PGN format from [Chess.com](https://www.chess.com) and [Lichess.org](https://lichess.org).

## Overview

`get-pgn` downloads games from both sites. Name the site first:

```bash
get-pgn chesscom -p magnuscarlsen
get-pgn lichess -p DrNykterstein
```

The tool is written in Go and compiles to one standalone binary for Windows, Linux, and macOS (Intel and Apple Silicon).

## Features

### Chess.com

- Download all games or specify number of months
- Output in PGN or JSON format
- Save to individual monthly files or a single combined file
- Update existing files with only the new games
- Filter by date, opponent, color, rated or casual, and game type
- Choose the output folder
- Download result tracking (reports success/failure counts)
- Proper User-Agent header compliance with Chess.com API
- Automatic retry after a rate limit, network error, or server error
- Input validation to prevent path traversal attacks

### Lichess.org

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
- Update an existing file with only the new games
- Choose the output folder
- Progress indicator during download
- Automatic retry after a rate limit, network error, or server error

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) 1.27.5 or later (Go 1.21 and later download it automatically)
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

# Build all binaries (6 total: Windows, Linux, macOS × amd64, arm64)
just build

# Binaries are created in ./bin/
ls bin/
# get-pgn-darwin-amd64
# get-pgn-darwin-arm64
# get-pgn-linux-amd64
# get-pgn-linux-arm64
# get-pgn-windows-amd64.exe
# get-pgn-windows-arm64.exe

# Build for current platform only (faster)
just build-local
```

### Manual Installation

Copy the appropriate binary for your platform to a directory in your `$PATH`:

```bash
# macOS - Intel
cp bin/get-pgn-darwin-amd64 /usr/local/bin/get-pgn

# macOS - Apple Silicon (M1/M2/M3/M4)
cp bin/get-pgn-darwin-arm64 /usr/local/bin/get-pgn

# Linux - x86_64
cp bin/get-pgn-linux-amd64 /usr/local/bin/get-pgn

# Linux - ARM64 (Raspberry Pi, AWS Graviton, etc.)
cp bin/get-pgn-linux-arm64 /usr/local/bin/get-pgn
```

## Usage

Both commands download only standard chess games. To include variants such as Chess960, add `-standard=false`.

### Chess.com

```
Usage: get-pgn chesscom -p <username> [options]

Download chess games from chess.com in PGN or JSON format.

Options:
  -p string    Player username to download games for (required)
  -l int       Number of months to download (default: all)
  -s           Save all games to a single file
  -f string    Output format: pgn or json (default "pgn")
  -standard    Leave out variants such as Chess960 (default: on)
               Use -standard=false to include them
  -o string    Folder for the files (default: current folder)
  -update      Download only what the existing files do not have
               Use the same options as in the first download

Filtering options:
  -since date  Only games that ended on or after this date (YYYY-MM-DD)
  -until date  Only games that ended before this date (YYYY-MM-DD)
  -vs string   Only games against this opponent
  -rated bool  Filter: 'true' for rated, 'false' for casual
  -type string Game types: bullet, blitz, rapid, daily
               Use commas for more than one, such as blitz,rapid
  -color str   Only games as: 'white' or 'black'
```

#### Examples

```bash
# Download all games for a player
get-pgn chesscom -p magnuscarlsen

# Download last 3 months of games
get-pgn chesscom -p magnuscarlsen -l 3

# Save all games to a single file
get-pgn chesscom -p magnuscarlsen -s

# Download in JSON format (includes more metadata)
get-pgn chesscom -p magnuscarlsen -f json

# Add new games to the single file
get-pgn chesscom -p magnuscarlsen -s -update

# Blitz and rapid games against one opponent, in the folder "games"
get-pgn chesscom -p magnuscarlsen -s -vs hikaru -type blitz,rapid -o games

# Combine options: last 6 months, single file, JSON format
get-pgn chesscom -p hikaru -l 6 -s -f json
```

#### Output Files

- **Multiple files (default):** `username_YYYY-MM.pgn` (one per month)
- **Single file (`-s`):** `username.pgn`. Each run replaces this file with the months that you requested. The newest game is first in PGN and last in JSON. If a month fails or no games match, the tool does not change this file. After a failed month, it saves the other months to `username.partial.pgn`.
- **JSON format (`-f json`):** `.json` extension instead of `.pgn`

### Lichess.org

```
Usage: get-pgn lichess -p <username> [options]

Download chess games from lichess.org in PGN format.

Required:
  -p string    Player username to download games for

Output options:
  -o string    Folder for the file (default: current folder)
  -update      Add only new games to the existing file
               Use the same options as in the first download

Filtering options:
  -max int     Maximum number of games to download
  -since date  Download games played after this date (YYYY-MM-DD)
  -until date  Download games played before this date (YYYY-MM-DD)
  -vs string   Only games against this opponent
  -rated bool  Filter: 'true' for rated, 'false' for casual
  -type string Game types: bullet, blitz, rapid, classical, chess960, etc.
               Use commas for more than one, such as blitz,rapid
  -color str   Only games as: 'white' or 'black'
  -analysed    Only games with computer analysis
  -standard    Leave out variants such as Chess960 (default: on)
               Use -standard=false to include them
               A variant in -type, such as chess960, also includes that variant

PGN content options:
  -clocks      Include clock times in PGN
  -evals       Include engine evaluations in PGN
  -opening     Include opening names in PGN
  -ongoing     Include ongoing games
  -sort string Sort: 'dateAsc' or 'dateDesc'
```

#### Game Types

Valid values for `-type`:
- `ultraBullet`, `bullet`, `blitz`, `rapid`, `classical`, `correspondence`
- `chess960`, `crazyhouse`, `antichess`, `atomic`, `horde`
- `kingOfTheHill`, `racingKings`, `threeCheck`

#### Examples

```bash
# Download all games for a player
get-pgn lichess -p DrNykterstein

# Download last 100 blitz games
get-pgn lichess -p DrNykterstein -max 100 -type blitz

# Add new blitz and rapid games to the existing file
get-pgn lichess -p DrNykterstein -type blitz,rapid -update

# Download games from 2024, rated only
get-pgn lichess -p DrNykterstein -since 2024-01-01 -rated true

# Download games against a specific opponent with clocks and evals
get-pgn lichess -p DrNykterstein -vs Hikaru -clocks -evals

# Download analyzed rapid games as white, sorted oldest first
get-pgn lichess -p DrNykterstein -type rapid -color white -analysed -sort dateAsc

# Download games with full PGN annotations
get-pgn lichess -p DrNykterstein -clocks -evals -opening
```

#### Output Files

Games are saved to `username_lichess.pgn` in the current directory. Each run replaces this file with the games that you requested. If the download stops early or no games match, the tool does not change this file. After an early stop, it saves the complete games to `username_lichess.partial.pgn`.

### Updating Files

With `-update`, the tool keeps the games that you have and adds the new ones. Use the same options as in the first download, because the tool does not record them.

- **Chess.com monthly files:** skips each month that already has a complete file. The newest file is always downloaded again.
- **Chess.com single file (`-s`):** downloads the months from the newest game in the file, and adds the games that are not in it.
- **Lichess:** downloads the games from 30 days before the newest game in the file, and adds the games that are not in it. A correspondence game that took longer than that can be missing. A full download includes it.

If there is no file yet, `-update` downloads everything. You cannot combine it with `-since`, `-until`, or `-max`, or with `-l` and `-s` together.

A run without `-update` replaces the files, also when you use filters. To keep a filtered download apart from your complete files, use `-o`.

## Authentication

### Chess.com

No authentication required. Chess.com's public API is freely accessible.

### Lichess.org

An API token is optional. Without a token, the tool uses anonymous access, which has a lower rate limit. To use a token, choose one of two methods:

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
LICHESS_API_TOKEN="your-token" get-pgn lichess -p username
```

#### Getting a Lichess API Token

1. Log in to [lichess.org](https://lichess.org)
2. Go to [https://lichess.org/account/oauth/token](https://lichess.org/account/oauth/token)
3. Create a new personal access token
4. No special scopes are required for downloading games

**Note:** If both are configured, `LICHESS_API_TOKEN` has priority over 1Password.

## API Documentation

This tool uses the official APIs:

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
├── cmd/get-pgn/       # Command line for both sites
├── internal/chesscom/ # Chess.com client
├── internal/lichess/  # Lichess client
├── internal/common/   # Shared HTTP and file code
├── pkg/validation/    # Username validation
├── bin/               # Compiled binaries (not tracked in git)
├── justfile           # Build system
└── README.md
```

### Building

```bash
# Build all platforms (6 binaries)
just build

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

# Test one package directory
just test-pkg internal

# Coverage summary
just coverage

# HTML coverage report (opens in browser)
just coverage-html
```

### Test Coverage

The tests cover:
- Input validation (player names, dangerous characters)
- URL parsing and construction
- Date parsing
- Game type validation
- API URL building with query parameters
- Edge cases (empty inputs, boundary conditions)

## Rate Limiting

Both APIs implement rate limiting:

- **Chess.com:** Returns HTTP 429 when rate limited.
- **Lichess:** Returns HTTP 429 when rate limited, and asks clients to wait a full minute.

The tool waits and tries again, up to four attempts in total. After a rate limit it waits one minute, or the time that the site asks for (at most five minutes). After a network or server error it waits 2, 4, and 8 seconds. If a Lichess connection drops during the download, the tool does not start again: it saves the complete games to the partial file.

## Security

- Player names are validated to prevent path traversal and injection attacks
- Files are created with restrictive permissions (0600)
- Lichess API tokens are never logged or displayed
- No hardcoded credentials in source code

## Troubleshooting

### "player not found" error

- Verify the username spelling (upper and lower case do not matter)
- Ensure the player has public games

### "rate limited (429)" error

- The tool already tried four times or the site asked for a long wait. Wait a few minutes before you run it again
- For Lichess, ensure you're using an API token for higher rate limits

### "No Lichess API token found" (Lichess)

This is a notice, not an error. The download continues with anonymous access. To use a token:

- Set the `LICHESS_API_TOKEN` environment variable, or
- Configure 1Password CLI with the correct item path

### Slow downloads

- Large game archives can take several minutes
- Lichess sends about 20 games per second, so a large account can take many minutes. The download stops only if no data arrives for 10 minutes
- Chess.com has a 2-minute timeout per monthly archive

## License

MIT License - See the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

## Acknowledgments

- [Chess.com](https://www.chess.com) for their public API
- [Lichess.org](https://lichess.org) for their excellent API and open-source platform
