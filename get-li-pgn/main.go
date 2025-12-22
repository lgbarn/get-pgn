package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Version can be set at build time with -ldflags
var version = "dev"

// HTTP client with timeout
var httpClient = &http.Client{
	Timeout: 5 * time.Minute, // Longer timeout for streaming downloads
}

// getAPIToken retrieves the Lichess API token from 1Password or environment variable
func getAPIToken() (string, error) {
	// Try 1Password first
	cmd := exec.Command("op", "read", "op://Private/Lichess API/credential")
	output, err := cmd.Output()
	if err == nil {
		token := strings.TrimSpace(string(output))
		if token != "" {
			return token, nil
		}
	}

	// Fall back to environment variable
	token := os.Getenv("LICHESS_API_TOKEN")
	if token != "" {
		return strings.TrimSpace(token), nil
	}

	return "", fmt.Errorf("no API token found: set LICHESS_API_TOKEN or configure 1Password CLI")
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

// downloadGames fetches all games for a player from Lichess
// Lichess API endpoint: https://lichess.org/api/games/user/{username}
// See: https://lichess.org/api#tag/Games/operation/apiGamesUser
func downloadGames(player, token, filename string) error {
	url := "https://lichess.org/api/games/user/" + player

	// Create HTTP request with authorization BEFORE sending
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	// Authorization required for higher rate limits
	req.Header.Set("Authorization", "Bearer "+token)
	// Request PGN format (not ndjson)
	req.Header.Set("Accept", "application/x-chess-pgn")

	response, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	// Handle rate limiting per Lichess API docs:
	// "If you receive an HTTP response with a 429 status, please wait a full minute"
	if response.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("rate limited (429) - wait a full minute before retrying")
	}
	if response.StatusCode == http.StatusNotFound {
		return fmt.Errorf("player '%s' not found", player)
	}
	if response.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid API token (401)")
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	// Create output file
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("opening file %s: %w", filename, err)
	}
	defer f.Close()

	fmt.Printf("Downloading games for %s to %s...\n", player, filename)

	reader := bufio.NewReader(response.Body)
	lineCount := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// Write any remaining data
				if line != "" {
					f.WriteString(line)
				}
				break
			}
			return fmt.Errorf("reading response: %w", err)
		}

		_, writeErr := f.WriteString(line)
		if writeErr != nil {
			return fmt.Errorf("writing to file: %w", writeErr)
		}
		lineCount++

		// Progress indicator every 1000 lines
		if lineCount%1000 == 0 {
			fmt.Printf("  Downloaded %d lines...\n", lineCount)
		}
	}

	fmt.Printf("Done! Downloaded %d lines to %s\n", lineCount, filename)
	return nil
}

func main() {
	var CurrPlayer string
	var showVersion bool

	flag.StringVar(&CurrPlayer, "p", "", "Player username to download games for")
	flag.BoolVar(&showVersion, "v", false, "Show version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: get-li-pgn [options]\n\n")
		fmt.Fprintf(os.Stderr, "Download chess games from lichess.org in PGN format.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nAuthentication:\n")
		fmt.Fprintf(os.Stderr, "  Set LICHESS_API_TOKEN environment variable, or\n")
		fmt.Fprintf(os.Stderr, "  Configure 1Password CLI with item at: op://Private/Lichess API/credential\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein      Download all games for DrNykterstein\n")
		fmt.Fprintf(os.Stderr, "  LICHESS_API_TOKEN=xxx get-li-pgn -p user  Using env var\n")
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("get-li-pgn version %s\n", version)
		os.Exit(0)
	}

	if err := validatePlayer(CurrPlayer); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	token, err := getAPIToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nTo fix this, either:\n")
		fmt.Fprintf(os.Stderr, "  1. Set the LICHESS_API_TOKEN environment variable\n")
		fmt.Fprintf(os.Stderr, "  2. Configure 1Password CLI with 'op://Private/Lichess API/credential'\n")
		os.Exit(1)
	}

	filename := CurrPlayer + ".pgn"

	if err := downloadGames(CurrPlayer, token, filename); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
