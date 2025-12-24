package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Version can be set at build time with -ldflags
var version = "dev"

// User-Agent header required by chess.com API
// See: https://www.chess.com/news/view/published-data-api
const userAgent = "get-pgn/1.0 (github.com/lgbarn/get-pgn)"

// AllMonths indicates downloading all available months
const AllMonths = 9999

// HTTP client with timeout
var httpClient = &http.Client{
	Timeout: 2 * time.Minute,
}

// ArchiveReader interface
type ArchiveReader interface {
	getArchiveList() []string
}

// ArchiveConstructor interface
type ArchiveConstructor interface {
	constructArchive(data []uint8) error
}

// ArchiveConstructorReader interface
type ArchiveConstructorReader interface {
	ArchiveConstructor
	ArchiveReader
}

// monthlyArchives https://api.chess.com/pub/player/<player>/games/archives
type monthlyArchives struct {
	Archives []string `json:"archives"`
}

// getArchiveList returns a list of archive links
func (ma *monthlyArchives) getArchiveList() []string {
	return ma.Archives
}

func (ma *monthlyArchives) constructArchive(data []uint8) error {
	if len(data) == 0 {
		return fmt.Errorf("empty data")
	}
	err := json.Unmarshal(data, ma)
	if err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}
	return nil
}

// validatePlayer validates the player name for safety
func validatePlayer(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("player name required")
	}

	// Check for dangerous characters that could be used for path traversal or injection
	dangerousChars := "/\\:*?\"<>|\x00\n\r\t;"
	if strings.ContainsAny(name, dangerousChars) {
		return fmt.Errorf("invalid characters in player name")
	}

	// Check for path traversal patterns
	if strings.Contains(name, "..") || strings.Contains(name, "%2F") || strings.Contains(name, "%2f") {
		return fmt.Errorf("invalid characters in player name")
	}

	return nil
}

// parseArchiveURL extracts year and month from a chess.com archive URL
func parseArchiveURL(archive string) (year, month string, err error) {
	if archive == "" {
		return "", "", fmt.Errorf("empty archive URL")
	}

	parts := strings.Split(archive, "/")
	if len(parts) < 9 {
		return "", "", fmt.Errorf("unexpected archive URL format: %s", archive)
	}

	return parts[7], parts[8], nil
}

// getArchiveDownloadURL constructs the download URL for an archive
// PGN format appends /pgn, JSON format uses the base URL
func getArchiveDownloadURL(archiveURL, format string) string {
	if format == "json" {
		return archiveURL
	}
	// Default to PGN
	return archiveURL + "/pgn"
}

// getOutputFilename constructs the output filename based on format and options
func getOutputFilename(player, year, month, format string, singleFile bool) string {
	ext := ".pgn"
	if format == "json" {
		ext = ".json"
	}

	if singleFile {
		return player + ext
	}
	return player + "_" + year + "-" + month + ext
}

// getLastXof returns the last N elements from a list
func getLastXof(count int, list []string) []string {
	if count <= 0 {
		return []string{}
	}
	if len(list) == 0 {
		return []string{}
	}
	if count >= len(list) {
		return list
	}
	return list[len(list)-count:]
}

func checkMonthsAvailable(getLastMonth int, acr ArchiveConstructorReader) int {
	if getLastMonth > 0 {
		if getLastMonth > len(acr.getArchiveList()) {
			getLastMonth = len(acr.getArchiveList())
			fmt.Printf("Downloading %d months of archived games\n", getLastMonth)
		}
	}
	return getLastMonth
}

// downloadArchive downloads a single archive to a file
// Chess.com PGN endpoint: https://api.chess.com/pub/player/{username}/games/{YYYY}/{MM}/pgn
// Chess.com JSON endpoint: https://api.chess.com/pub/player/{username}/games/{YYYY}/{MM}
func downloadArchive(url, filename, format string) error {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("opening file %s: %w", filename, err)
	}
	defer f.Close()

	// Ensure file is synced and closed properly
	syncAndClose := func() error {
		if err := f.Sync(); err != nil {
			return fmt.Errorf("syncing file: %w", err)
		}
		return nil
	}
	defer syncAndClose() // Best effort sync on any exit path

	// Create request with proper User-Agent header (required by chess.com)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	if format == "json" {
		req.Header.Set("Accept", "application/json")
	} else {
		req.Header.Set("Accept", "application/x-chess-pgn")
	}

	response, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("rate limited (429) - wait and retry")
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	_, err = io.Copy(f, response.Body)
	if err != nil {
		return fmt.Errorf("copying response: %w", err)
	}

	_, err = f.WriteString("\n")
	if err != nil {
		return fmt.Errorf("writing newline: %w", err)
	}

	return nil
}

// DownloadResult tracks the outcome of downloading multiple archives
type DownloadResult struct {
	Succeeded int
	Failed    int
}

func writePGNFiles(getLastMonth int, acr ArchiveConstructorReader, currFile string, CurrPlayer string, UseSingleFile bool, format string) (*DownloadResult, error) {
	result := &DownloadResult{}

	for _, archive := range getLastXof(getLastMonth, acr.getArchiveList()) {
		filename, err := getFileName(archive, CurrPlayer, UseSingleFile, currFile, format)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: %v, skipping archive\n", err)
			result.Failed++
			continue
		}
		fmt.Println(filename)

		downloadURL := getArchiveDownloadURL(archive, format)
		if err := downloadArchive(downloadURL, filename, format); err != nil {
			fmt.Fprintf(os.Stderr, "Error downloading archive: %v\n", err)
			result.Failed++
			continue
		}
		result.Succeeded++
	}

	if result.Succeeded == 0 && result.Failed > 0 {
		return result, fmt.Errorf("all %d downloads failed", result.Failed)
	}
	return result, nil
}

func getFileName(archive string, CurrPlayer string, UseSingleFile bool, currFile string, format string) (string, error) {
	year, month, err := parseArchiveURL(archive)
	if err != nil {
		return "", err
	}

	fmt.Printf("Downloading games from %s/%s for %s\n", month, year, CurrPlayer)
	if !UseSingleFile {
		currFile = getOutputFilename(CurrPlayer, year, month, format, false)
	}
	return currFile, nil
}

// getPlayerData fetches the list of game archives for a player
// Chess.com archives endpoint: https://api.chess.com/pub/player/{username}/games/archives
func getPlayerData(player string) ([]byte, error) {
	apiURL := fmt.Sprintf("https://api.chess.com/pub/player/%s/games/archives", url.PathEscape(player))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	response, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("rate limited (429) - wait and retry")
	}
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("player '%s' not found", player)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	return data, nil
}

func main() {
	var CurrPlayer string
	var UseSingleFile bool
	var getLastMonth int
	var showVersion bool
	var format string

	flag.StringVar(&CurrPlayer, "p", "", "Player username to download games for")
	flag.IntVar(&getLastMonth, "l", AllMonths, "Number of months to download (default: all)")
	flag.BoolVar(&UseSingleFile, "s", false, "Save all games to a single file")
	flag.BoolVar(&showVersion, "v", false, "Show version")
	flag.StringVar(&format, "f", "pgn", "Output format: pgn or json")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: get-pgn [options]\n\n")
		fmt.Fprintf(os.Stderr, "Download chess games from chess.com in PGN or JSON format.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen           Download all games in PGN\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -l 3      Download last 3 months\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -s        Save to single file\n")
		fmt.Fprintf(os.Stderr, "  get-pgn -p magnuscarlsen -f json   Download in JSON format\n")
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("get-pgn version %s\n", version)
		os.Exit(0)
	}

	if err := validatePlayer(CurrPlayer); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Validate format
	if format != "pgn" && format != "json" {
		fmt.Fprintf(os.Stderr, "Error: invalid format %q, must be 'pgn' or 'json'\n", format)
		flag.Usage()
		os.Exit(1)
	}

	var acr ArchiveConstructorReader = &monthlyArchives{}
	ext := ".pgn"
	if format == "json" {
		ext = ".json"
	}
	var currFile = CurrPlayer + ext

	playerData, err := getPlayerData(CurrPlayer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching player data: %v\n", err)
		os.Exit(1)
	}

	if err := acr.constructArchive(playerData); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing player data: %v\n", err)
		os.Exit(1)
	}

	getLastMonth = checkMonthsAvailable(getLastMonth, acr)

	result, err := writePGNFiles(getLastMonth, acr, currFile, CurrPlayer, UseSingleFile, format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing files: %v\n", err)
		os.Exit(1)
	}

	if result.Failed > 0 {
		fmt.Printf("Downloaded %d archives successfully, %d failed\n", result.Succeeded, result.Failed)
	} else {
		fmt.Printf("Downloaded %d archives successfully\n", result.Succeeded)
	}
}
