package lichess

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/pkg/validation"
)

// updateOverlap is how far before the newest game an update starts. The since
// option uses the start of a game, so a slow game can appear later than others.
const updateOverlap = 30 * 24 * time.Hour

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
	filename := filepath.Join(opts.OutputDir, player+"_lichess.pgn")

	var old [][]byte // the games of the file to update
	if opts.Update {
		if old, err = d.readGames(filename); err != nil {
			return nil, err
		}
		if len(old) > 0 {
			newest, err := common.NewestDate(old, "UTCDate", "Date")
			if err != nil {
				return nil, fmt.Errorf("cannot update %s: %w", filename, err)
			}
			fmt.Printf("Updating %s, newest game is from %s\n", filename, newest.Format(time.DateOnly))
			opts.Since = max(newest.Add(-updateOverlap).UnixMilli(), 1)
		}
	}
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

	// Hold the games in memory until the download is complete. The HTTP client
	// limits the size.
	var games bytes.Buffer
	reader := bufio.NewReader(response.Body)
	gameCount := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				games.WriteString(line) // a last line without a newline
				break
			}
			return nil, d.savePartial(filepath.Join(opts.OutputDir, player+"_lichess.partial.pgn"), filename, games.Bytes(), gameCount, opts.standardOnly(), err)
		}

		games.WriteString(line)

		// Count games (each game starts with [Event)
		if strings.HasPrefix(line, "[Event ") {
			gameCount++
		}

		// Progress indicator every 50 games
		if gameCount > 0 && gameCount%50 == 0 && strings.HasPrefix(line, "[Event ") {
			fmt.Printf("  Downloaded %d games...\n", gameCount)
		}
	}

	data := games.Bytes()
	if opts.standardOnly() {
		var skipped int
		if data, skipped = removeVariants(data); skipped > 0 {
			fmt.Printf("  Left out %d variant games\n", skipped)
			gameCount -= skipped
		}
	}
	// Lichess can send more games than max when the request has a perfType.
	if opts.Max > 0 && gameCount > opts.Max {
		data = firstGames(data, opts.Max)
		gameCount = opts.Max
	}
	if len(bytes.TrimSpace(data)) == 0 {
		fmt.Printf("No games found, %s was not changed\n", filename)
		return &DownloadResult{Filename: filename}, nil
	}
	if len(old) > 0 {
		games := common.MergeGames(old, common.SplitGames(data), gameKey, opts.Sort != "dateAsc")
		fmt.Printf("  Added %d new games\n", common.CountNew(games, old, gameKey))
		data = common.JoinGames(games)
		gameCount = len(games)
	}
	lineCount := bytes.Count(data, []byte("\n"))

	if err := d.fileWriter.Replace(filename, data); err != nil {
		return nil, fmt.Errorf("writing file %s: %w", filename, err)
	}

	if len(old) > 0 {
		fmt.Printf("Done! %s has %d games (%d lines)\n", filename, gameCount, lineCount)
	} else {
		fmt.Printf("Done! Downloaded %d games (%d lines) to %s\n", gameCount, lineCount, filename)
	}
	return &DownloadResult{
		GameCount: gameCount,
		LineCount: lineCount,
		Filename:  filename,
	}, nil
}

// readGames returns the games in filename, or none if it does not exist.
func (d *Downloader) readGames(filename string) ([][]byte, error) {
	data, err := d.fileWriter.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return common.SplitGames(data), err
}

// gameKey identifies a game. The Site tag has the address of the game.
func gameKey(game []byte) string {
	if site := common.Tag(game, "Site"); strings.HasPrefix(site, "https://lichess.org/") {
		return site
	}
	return string(game)
}

// firstGames returns the first n games.
func firstGames(games []byte, n int) []byte {
	end := 0
	for ; n > 0; n-- {
		next := bytes.Index(games[end:], []byte("\n[Event ")) + 1
		if next == 0 {
			return games
		}
		end += next
	}
	return games[:end]
}

// removeVariants removes the games that have a Variant tag other than
// "Standard". The game types of Lichess do not separate games that start from
// a custom position ("From Position") from standard games.
func removeVariants(games []byte) (standard []byte, skipped int) {
	for len(games) > 0 {
		end := bytes.Index(games, []byte("\n[Event ")) + 1
		if end == 0 {
			end = len(games)
		}
		game := games[:end]
		games = games[end:]
		if bytes.Contains(game, []byte("\n[Variant ")) && !bytes.Contains(game, []byte("\n[Variant \"Standard\"]")) {
			skipped++
			continue
		}
		standard = append(standard, game...)
	}
	return standard, skipped
}

// savePartial handles a download that stopped early. It saves the complete
// games to a separate file and does not change the older file.
func (d *Downloader) savePartial(partial, filename string, games []byte, gameCount int, standardOnly bool, readErr error) error {
	err := fmt.Errorf("reading response: %w: %s was not changed", readErr, filename)

	// The last game can be incomplete, so remove it.
	end := bytes.LastIndex(games, []byte("\n[Event ")) + 1
	if end == 0 {
		return err
	}
	games = games[:end]
	gameCount-- // the incomplete game
	if standardOnly {
		var skipped int
		games, skipped = removeVariants(games)
		gameCount -= skipped
		if gameCount == 0 {
			return err
		}
	}
	if writeErr := d.fileWriter.Replace(partial, games); writeErr != nil {
		return fmt.Errorf("%w, writing %s failed: %w", err, partial, writeErr)
	}
	return fmt.Errorf("%w, %d games are in %s", err, gameCount, partial)
}
