package lichess

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/pkg/validation"
)

// Downloader handles downloading games from Lichess.
type Downloader struct {
	httpClient    common.HTTPClient
	fileWriter    common.FileWriter
	tokenProvider TokenProvider
}

// NewDownloader creates a new Lichess Downloader with the given dependencies.
func NewDownloader(httpClient common.HTTPClient, fileWriter common.FileWriter, tokenProvider TokenProvider) *Downloader {
	return &Downloader{
		httpClient:    httpClient,
		fileWriter:    fileWriter,
		tokenProvider: tokenProvider,
	}
}

// DownloadResult contains the result of downloading games.
type DownloadResult struct {
	GameCount int
	LineCount int
	Filename  string
}

// DownloadGames fetches games for a player from Lichess with the specified options.
func (d *Downloader) DownloadGames(player string, opts ExportOptions) (*DownloadResult, error) {
	// Validate player
	if err := validation.ValidatePlayer(player); err != nil {
		return nil, fmt.Errorf("invalid player: %w", err)
	}

	// Validate options
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}

	// Get API token. A missing token is not an error: use anonymous access.
	token, err := d.tokenProvider.GetToken()
	if errors.Is(err, ErrNoToken) {
		fmt.Println("No Lichess API token found. Using anonymous access (lower rate limit).")
	} else if err != nil {
		return nil, fmt.Errorf("getting API token: %w", err)
	}

	// The suffix prevents a conflict with the Chess.com file for the same name.
	filename := player + "_lichess.pgn"
	apiURL := BuildAPIURL(player, opts)

	// Create HTTP request with authorization
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/x-chess-pgn")

	response, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	// Handle rate limiting per Lichess API docs
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("rate limited (429) - wait a full minute before retrying")
	}
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("player '%s' not found", player)
	}
	if response.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("invalid API token (401)")
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	fmt.Printf("Downloading games for %s to %s...\n", player, filename)
	if opts.Max > 0 {
		fmt.Printf("  Max games: %d\n", opts.Max)
	}
	if opts.PerfType != "" {
		fmt.Printf("  Game type: %s\n", opts.PerfType)
	}
	if opts.Rated != "" {
		fmt.Printf("  Rated: %s\n", opts.Rated)
	}

	// Hold the games in memory until the download is complete. The rate limit
	// and LichessTimeout keep the size small.
	var games bytes.Buffer
	reader := bufio.NewReader(response.Body)
	lineCount := 0
	gameCount := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				games.WriteString(line) // a last line without a newline
				break
			}
			return nil, d.savePartial(player, filename, games.Bytes(), gameCount, err)
		}

		games.WriteString(line)
		lineCount++

		// Count games (each game starts with [Event)
		if strings.HasPrefix(line, "[Event ") {
			gameCount++
		}

		// Progress indicator every 50 games
		if gameCount > 0 && gameCount%50 == 0 && strings.HasPrefix(line, "[Event ") {
			fmt.Printf("  Downloaded %d games...\n", gameCount)
		}
	}

	if err := d.fileWriter.Replace(filename, games.Bytes()); err != nil {
		return nil, fmt.Errorf("writing file %s: %w", filename, err)
	}

	fmt.Printf("Done! Downloaded %d games (%d lines) to %s\n", gameCount, lineCount, filename)
	return &DownloadResult{
		GameCount: gameCount,
		LineCount: lineCount,
		Filename:  filename,
	}, nil
}

// savePartial handles a download that stopped early. It saves the complete
// games to a separate file and does not change the older file.
func (d *Downloader) savePartial(player, filename string, games []byte, gameCount int, readErr error) error {
	err := fmt.Errorf("reading response: %w: %s was not changed", readErr, filename)

	// The last game can be incomplete, so remove it.
	end := bytes.LastIndex(games, []byte("\n[Event ")) + 1
	if end == 0 {
		return err
	}
	partial := player + "_lichess.partial.pgn"
	if writeErr := d.fileWriter.Replace(partial, games[:end]); writeErr != nil {
		return fmt.Errorf("%w, writing %s failed: %w", err, partial, writeErr)
	}
	return fmt.Errorf("%w, %d games are in %s", err, gameCount-1, partial)
}
