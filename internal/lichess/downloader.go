package lichess

import (
	"bufio"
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

	// Get API token
	token, err := d.tokenProvider.GetToken()
	if err != nil {
		return nil, fmt.Errorf("getting API token: %w", err)
	}

	filename := player + ".pgn"
	apiURL := BuildAPIURL(player, opts)

	// Create HTTP request with authorization
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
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

	// Create output file
	f, err := d.fileWriter.Create(filename)
	if err != nil {
		return nil, fmt.Errorf("opening file %s: %w", filename, err)
	}
	defer f.Close()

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

	reader := bufio.NewReader(response.Body)
	lineCount := 0
	gameCount := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// Write any remaining data
				if line != "" {
					if _, err := f.Write([]byte(line)); err != nil {
						return nil, fmt.Errorf("writing final line: %w", err)
					}
				}
				break
			}
			return nil, fmt.Errorf("reading response: %w", err)
		}

		if _, err := f.Write([]byte(line)); err != nil {
			return nil, fmt.Errorf("writing to file: %w", err)
		}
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

	if err := f.Sync(); err != nil {
		return nil, fmt.Errorf("syncing file: %w", err)
	}

	fmt.Printf("Done! Downloaded %d games (%d lines) to %s\n", gameCount, lineCount, filename)
	return &DownloadResult{
		GameCount: gameCount,
		LineCount: lineCount,
		Filename:  filename,
	}, nil
}
