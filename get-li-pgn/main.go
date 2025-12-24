package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Version can be set at build time with -ldflags
var version = "dev"

// HTTP client with timeout
var httpClient = &http.Client{
	Timeout: 10 * time.Minute, // Longer timeout for large downloads
}

// Valid performance types (game variants/speeds)
var validPerfTypes = map[string]bool{
	"ultraBullet":    true,
	"bullet":         true,
	"blitz":          true,
	"rapid":          true,
	"classical":      true,
	"correspondence": true,
	"chess960":       true,
	"crazyhouse":     true,
	"antichess":      true,
	"atomic":         true,
	"horde":          true,
	"kingOfTheHill":  true,
	"racingKings":    true,
	"threeCheck":     true,
}

// ExportOptions contains all filtering and formatting options for game export
type ExportOptions struct {
	Max      int    // Maximum number of games
	Since    int64  // Games played since (Unix milliseconds)
	Until    int64  // Games played until (Unix milliseconds)
	Vs       string // Only games against this opponent
	Rated    string // "true" for rated only, "false" for casual only
	PerfType string // Game type filter (bullet, blitz, etc.)
	Color    string // "white" or "black"
	Analysed bool   // Only games with computer analysis
	Clocks   bool   // Include clock times in PGN
	Evals    bool   // Include engine evaluations in PGN
	Opening  bool   // Include opening names in PGN
	Ongoing  bool   // Include ongoing games
	Sort     string // Sort order: "dateAsc" or "dateDesc"
}

// Token caching to avoid repeated 1Password lookups
var (
	cachedToken string
	tokenOnce   sync.Once
	tokenErr    error
)

// getAPIToken retrieves the Lichess API token, caching the result
func getAPIToken() (string, error) {
	tokenOnce.Do(func() {
		cachedToken, tokenErr = fetchAPIToken()
	})
	return cachedToken, tokenErr
}

// fetchAPIToken retrieves the Lichess API token from 1Password or environment variable
func fetchAPIToken() (string, error) {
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

// parseDate parses a date string (YYYY-MM-DD or YYYY/MM/DD) into Unix milliseconds
func parseDate(dateStr string) (int64, error) {
	if dateStr == "" {
		return 0, fmt.Errorf("empty date string")
	}

	// Try YYYY-MM-DD format
	t, err := time.Parse("2006-01-02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	// Try YYYY/MM/DD format
	t, err = time.Parse("2006/01/02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	return 0, fmt.Errorf("invalid date format: %s (use YYYY-MM-DD)", dateStr)
}

// validatePerfType validates the game type
func validatePerfType(perfType string) error {
	if perfType == "" {
		return fmt.Errorf("empty performance type")
	}
	if !validPerfTypes[perfType] {
		valid := make([]string, 0, len(validPerfTypes))
		for k := range validPerfTypes {
			valid = append(valid, k)
		}
		return fmt.Errorf("invalid performance type: %s (valid: %s)", perfType, strings.Join(valid, ", "))
	}
	return nil
}

// validateColor validates the color parameter
func validateColor(color string) error {
	if color != "white" && color != "black" {
		return fmt.Errorf("invalid color: %s (use 'white' or 'black')", color)
	}
	return nil
}

// validateSort validates the sort order
func validateSort(sort string) error {
	if sort != "dateAsc" && sort != "dateDesc" {
		return fmt.Errorf("invalid sort: %s (use 'dateAsc' or 'dateDesc')", sort)
	}
	return nil
}

// buildAPIURL constructs the API URL with query parameters
func buildAPIURL(player string, opts ExportOptions) string {
	baseURL := "https://lichess.org/api/games/user/" + player

	params := url.Values{}

	if opts.Max > 0 {
		params.Set("max", strconv.Itoa(opts.Max))
	}
	if opts.Since > 0 {
		params.Set("since", strconv.FormatInt(opts.Since, 10))
	}
	if opts.Until > 0 {
		params.Set("until", strconv.FormatInt(opts.Until, 10))
	}
	if opts.Vs != "" {
		params.Set("vs", opts.Vs)
	}
	if opts.Rated != "" {
		params.Set("rated", opts.Rated)
	}
	if opts.PerfType != "" {
		params.Set("perfType", opts.PerfType)
	}
	if opts.Color != "" {
		params.Set("color", opts.Color)
	}
	if opts.Analysed {
		params.Set("analysed", "true")
	}
	if opts.Clocks {
		params.Set("clocks", "true")
	}
	if opts.Evals {
		params.Set("evals", "true")
	}
	if opts.Opening {
		params.Set("opening", "true")
	}
	if opts.Ongoing {
		params.Set("ongoing", "true")
	}
	if opts.Sort != "" {
		params.Set("sort", opts.Sort)
	}

	if len(params) > 0 {
		return baseURL + "?" + params.Encode()
	}
	return baseURL
}

// downloadGames fetches games for a player from Lichess with the specified options
// Lichess API endpoint: https://lichess.org/api/games/user/{username}
// See: https://lichess.org/api#tag/Games/operation/apiGamesUser
func downloadGames(player, token, filename string, opts ExportOptions) error {
	apiURL := buildAPIURL(player, opts)

	// Create HTTP request with authorization BEFORE sending
	req, err := http.NewRequest("GET", apiURL, nil)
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

	// Ensure file is synced on exit
	defer func() {
		f.Sync() // Best effort sync
	}()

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
					if _, err := f.WriteString(line); err != nil {
						return fmt.Errorf("writing final line: %w", err)
					}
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

		// Count games (each game starts with [Event)
		if strings.HasPrefix(line, "[Event ") {
			gameCount++
		}

		// Progress indicator every 50 games
		if gameCount > 0 && gameCount%50 == 0 && strings.HasPrefix(line, "[Event ") {
			fmt.Printf("  Downloaded %d games...\n", gameCount)
		}
	}

	fmt.Printf("Done! Downloaded %d games (%d lines) to %s\n", gameCount, lineCount, filename)
	return nil
}

func main() {
	var (
		player      string
		showVersion bool
		// Filtering options
		maxGames int
		since    string
		until    string
		vs       string
		rated    string
		perfType string
		color    string
		analysed bool
		// PGN options
		clocks  bool
		evals   bool
		opening bool
		ongoing bool
		sort    string
	)

	// Basic options
	flag.StringVar(&player, "p", "", "Player username to download games for")
	flag.BoolVar(&showVersion, "v", false, "Show version")

	// Filtering options
	flag.IntVar(&maxGames, "max", 0, "Maximum number of games to download")
	flag.StringVar(&since, "since", "", "Download games played after this date (YYYY-MM-DD)")
	flag.StringVar(&until, "until", "", "Download games played before this date (YYYY-MM-DD)")
	flag.StringVar(&vs, "vs", "", "Only games against this opponent")
	flag.StringVar(&rated, "rated", "", "Filter by rated/casual: 'true' or 'false'")
	flag.StringVar(&perfType, "type", "", "Game type: bullet, blitz, rapid, classical, correspondence, chess960, etc.")
	flag.StringVar(&color, "color", "", "Only games played as: 'white' or 'black'")
	flag.BoolVar(&analysed, "analysed", false, "Only games with computer analysis")

	// PGN content options
	flag.BoolVar(&clocks, "clocks", false, "Include clock times in PGN")
	flag.BoolVar(&evals, "evals", false, "Include engine evaluations in PGN")
	flag.BoolVar(&opening, "opening", false, "Include opening names in PGN")
	flag.BoolVar(&ongoing, "ongoing", false, "Include ongoing games")
	flag.StringVar(&sort, "sort", "", "Sort order: 'dateAsc' or 'dateDesc'")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: get-li-pgn [options] -p <username>\n\n")
		fmt.Fprintf(os.Stderr, "Download chess games from lichess.org in PGN format.\n\n")
		fmt.Fprintf(os.Stderr, "Required:\n")
		fmt.Fprintf(os.Stderr, "  -p string    Player username to download games for\n\n")
		fmt.Fprintf(os.Stderr, "Filtering options:\n")
		fmt.Fprintf(os.Stderr, "  -max int     Maximum number of games to download\n")
		fmt.Fprintf(os.Stderr, "  -since date  Download games played after this date (YYYY-MM-DD)\n")
		fmt.Fprintf(os.Stderr, "  -until date  Download games played before this date (YYYY-MM-DD)\n")
		fmt.Fprintf(os.Stderr, "  -vs string   Only games against this opponent\n")
		fmt.Fprintf(os.Stderr, "  -rated bool  Filter: 'true' for rated, 'false' for casual\n")
		fmt.Fprintf(os.Stderr, "  -type string Game type: bullet, blitz, rapid, classical, chess960, etc.\n")
		fmt.Fprintf(os.Stderr, "  -color str   Only games as: 'white' or 'black'\n")
		fmt.Fprintf(os.Stderr, "  -analysed    Only games with computer analysis\n\n")
		fmt.Fprintf(os.Stderr, "PGN content options:\n")
		fmt.Fprintf(os.Stderr, "  -clocks      Include clock times in PGN\n")
		fmt.Fprintf(os.Stderr, "  -evals       Include engine evaluations in PGN\n")
		fmt.Fprintf(os.Stderr, "  -opening     Include opening names in PGN\n")
		fmt.Fprintf(os.Stderr, "  -ongoing     Include ongoing games\n")
		fmt.Fprintf(os.Stderr, "  -sort string Sort: 'dateAsc' or 'dateDesc'\n\n")
		fmt.Fprintf(os.Stderr, "Other options:\n")
		fmt.Fprintf(os.Stderr, "  -v           Show version\n\n")
		fmt.Fprintf(os.Stderr, "Authentication:\n")
		fmt.Fprintf(os.Stderr, "  Set LICHESS_API_TOKEN environment variable, or\n")
		fmt.Fprintf(os.Stderr, "  Configure 1Password CLI: op://Private/Lichess API/credential\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -max 100 -type blitz\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -since 2024-01-01 -rated true\n")
		fmt.Fprintf(os.Stderr, "  get-li-pgn -p DrNykterstein -vs Hikaru -clocks -evals\n")
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("get-li-pgn version %s\n", version)
		os.Exit(0)
	}

	// Validate required options
	if err := validatePlayer(player); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Build export options
	opts := ExportOptions{
		Max:      maxGames,
		Clocks:   clocks,
		Evals:    evals,
		Opening:  opening,
		Ongoing:  ongoing,
		Analysed: analysed,
	}

	// Parse and validate optional parameters
	if since != "" {
		ts, err := parseDate(since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --since date: %v\n", err)
			os.Exit(1)
		}
		opts.Since = ts
	}

	if until != "" {
		ts, err := parseDate(until)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --until date: %v\n", err)
			os.Exit(1)
		}
		opts.Until = ts
	}

	if vs != "" {
		if err := validatePlayer(vs); err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --vs player: %v\n", err)
			os.Exit(1)
		}
		opts.Vs = vs
	}

	if rated != "" {
		if rated != "true" && rated != "false" {
			fmt.Fprintf(os.Stderr, "Error: --rated must be 'true' or 'false'\n")
			os.Exit(1)
		}
		opts.Rated = rated
	}

	if perfType != "" {
		if err := validatePerfType(perfType); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.PerfType = perfType
	}

	if color != "" {
		if err := validateColor(color); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.Color = color
	}

	if sort != "" {
		if err := validateSort(sort); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		opts.Sort = sort
	}

	// Get API token
	token, err := getAPIToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nTo fix this, either:\n")
		fmt.Fprintf(os.Stderr, "  1. Set the LICHESS_API_TOKEN environment variable\n")
		fmt.Fprintf(os.Stderr, "  2. Configure 1Password CLI with 'op://Private/Lichess API/credential'\n")
		os.Exit(1)
	}

	filename := player + ".pgn"

	if err := downloadGames(player, token, filename, opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
