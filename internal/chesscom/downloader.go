package chesscom

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/pkg/validation"
)

// AllMonths indicates downloading all available months.
const AllMonths = 9999

// errRateLimited means that the site still refuses requests after all attempts.
var errRateLimited = errors.New("rate limited (429) - wait and retry")

// validTimeClasses contains the game types of Chess.com.
var validTimeClasses = []string{"bullet", "blitz", "rapid", "daily"}

// archiveMargin allows for small differences between the end time of a game and
// the month in which Chess.com lists it.
const archiveMargin = 24 * time.Hour

// DownloadConfig contains all configuration for downloading games.
type DownloadConfig struct {
	Player      string // Player username (validated)
	MonthsLimit int    // Number of months to download (0 or AllMonths = all)
	SingleFile  bool   // Combine all games into one file
	Format      string // "pgn" or "json"
	Standard    bool   // Leave out variant games, such as Chess960
	OutputDir   string // Folder for the files (empty = current folder)
	Update      bool   // Download only what the existing files do not have

	Since int64    // Only games that ended at or after this time (Unix milliseconds)
	Until int64    // Only games that ended before this time (Unix milliseconds)
	Vs    string   // Only games against this opponent
	Color string   // "white" or "black"
	Rated string   // "true" for rated only, "false" for casual only
	Types []string // Only these time classes, such as "blitz"
}

// filtered reports whether options other than Standard select the games.
func (c *DownloadConfig) filtered() bool {
	return c.Since > 0 || c.Until > 0 || c.Vs != "" || c.Color != "" || c.Rated != "" || len(c.Types) > 0
}

// path returns the location of an output file.
func (c *DownloadConfig) path(name string) string {
	return filepath.Join(c.OutputDir, name+c.GetExtension())
}

// Validate checks that the config is valid.
func (c *DownloadConfig) Validate() error {
	if err := validation.ValidatePlayer(c.Player); err != nil {
		return fmt.Errorf("invalid player: %w", err)
	}
	if c.Format == "" {
		c.Format = "pgn"
	}
	if c.Format != "pgn" && c.Format != "json" {
		return fmt.Errorf("invalid format %q, must be 'pgn' or 'json'", c.Format)
	}
	if c.MonthsLimit < 0 {
		return fmt.Errorf("invalid number of months %d, must not be negative", c.MonthsLimit)
	}
	if c.Vs != "" {
		if err := validation.ValidatePlayer(c.Vs); err != nil {
			return fmt.Errorf("invalid opponent: %w", err)
		}
	}
	if c.Color != "" && c.Color != "white" && c.Color != "black" {
		return fmt.Errorf("invalid color: %s (use 'white' or 'black')", c.Color)
	}
	if c.Rated != "" && c.Rated != "true" && c.Rated != "false" {
		return fmt.Errorf("invalid rated value: must be 'true' or 'false'")
	}
	for _, t := range c.Types {
		if !slices.Contains(validTimeClasses, t) {
			return fmt.Errorf("invalid game type: %q (valid: %s)", t, strings.Join(validTimeClasses, ", "))
		}
	}
	if c.Since > 0 && c.Until > 0 && c.Since >= c.Until {
		return fmt.Errorf("invalid dates: since must be earlier than until")
	}
	if c.Update && (c.Since > 0 || c.Until > 0) {
		return fmt.Errorf("update cannot be used with since or until")
	}
	if c.Update && c.SingleFile && c.MonthsLimit > 0 && c.MonthsLimit != AllMonths {
		return fmt.Errorf("update of a single file cannot be used with a number of months")
	}
	return nil
}

// GetExtension returns the file extension for the configured format.
func (c *DownloadConfig) GetExtension() string {
	if c.Format == "json" {
		return ".json"
	}
	return ".pgn"
}

// Downloader handles downloading games from Chess.com.
type Downloader struct {
	httpClient common.HTTPClient
	fileWriter common.FileWriter
	userAgent  string
}

// NewDownloader creates a new Downloader with the given dependencies.
func NewDownloader(httpClient common.HTTPClient, fileWriter common.FileWriter) *Downloader {
	return &Downloader{
		httpClient: httpClient,
		fileWriter: fileWriter,
		userAgent:  common.ChessComUserAgent,
	}
}

// Download fetches game archives and saves them to files.
func (d *Downloader) Download(config DownloadConfig, archive Archive) (*common.DownloadResult, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	result := &common.DownloadResult{}
	urls := archive.URLs()

	// Apply months limit
	if config.MonthsLimit > 0 && config.MonthsLimit != AllMonths && config.MonthsLimit < len(urls) {
		urls = GetLastN(config.MonthsLimit, urls)
	}

	urls = monthsBetween(urls, config.Since, config.Until)

	var old []byte // the single file to update
	if config.Update {
		var err error
		if config.SingleFile {
			urls, old, err = d.monthsAfterFile(config, urls)
		} else {
			urls, err = d.monthsToRefresh(config, urls)
		}
		if err != nil {
			return nil, err
		}
	}

	var months [][]byte // months for single file mode, written after the loop

	for i, archiveURL := range urls {
		year, month, err := ParseArchiveURL(archiveURL)
		if err != nil {
			fmt.Printf("Warning: %v, skipping archive\n", err)
			result.Failed++
			continue
		}

		fmt.Printf("Downloading games from %s/%s for %s\n", month, year, config.Player)

		data, games, err := d.fetchMonth(archiveURL, config)
		if errors.Is(err, errRateLimited) {
			// The client already waited, so more requests are not useful.
			fmt.Printf("Error downloading archive: %v\n", err)
			result.Failed += len(urls) - i
			break
		}
		if err != nil {
			fmt.Printf("Error downloading archive: %v\n", err)
			result.Failed++
			continue
		}

		if config.SingleFile {
			months = append(months, data)
			result.Succeeded++
			continue
		}

		if config.filtered() && games == 0 {
			result.Succeeded++
			continue
		}

		filename := config.path(monthName(config.Player, year, month))
		if err := d.fileWriter.Replace(filename, append(data, '\n')); err != nil {
			fmt.Printf("Error writing %s: %v\n", filename, err)
			result.Failed++
			continue
		}
		fmt.Println(filename)
		result.Succeeded++
		result.Files = append(result.Files, filename)
	}

	if result.Succeeded == 0 && result.Failed > 0 {
		return result, fmt.Errorf("all %d downloads failed", result.Failed)
	}
	if len(months) > 0 {
		return result, d.writeSingleFile(config, months, old, result)
	}
	return result, nil
}

// writeSingleFile combines the months into one file. If a month failed, it
// writes a separate partial file, so that a complete older file is not lost. The
// games are added to the games in old, if there are any.
func (d *Downloader) writeSingleFile(config DownloadConfig, months [][]byte, old []byte, result *common.DownloadResult) error {
	combined, err := combineMonths(months, config.Format)
	if err != nil {
		return err
	}

	filename := config.path(config.Player)
	if combined == nil && result.Failed == 0 {
		fmt.Printf("No games found, %s was not changed\n", filename)
		return nil
	}
	target := filename
	if result.Failed > 0 {
		if combined == nil {
			return fmt.Errorf("%d of %d downloads failed: %s was not changed, the other months have no games",
				result.Failed, result.Failed+result.Succeeded, filename)
		}
		target = config.path(config.Player + ".partial")
	} else if len(old) > 0 {
		var added int
		if combined, added, err = mergeFile(old, combined, config.Format); err != nil {
			return err
		}
		fmt.Printf("Added %d new games\n", added)
	}
	if err := d.fileWriter.Replace(target, combined); err != nil {
		return fmt.Errorf("writing %s: %w", target, err)
	}
	fmt.Println(target)
	result.Files = append(result.Files, target)

	if result.Failed > 0 {
		return fmt.Errorf("%d of %d downloads failed: %s was not changed, other months are in %s",
			result.Failed, result.Failed+result.Succeeded, filename, target)
	}
	return nil
}

// monthlyGames is the JSON document that Chess.com returns for one month.
type monthlyGames struct {
	Games []json.RawMessage `json:"games"`
}

// combineMonths joins PGN text, or merges JSON months into one document with
// the same structure as a single month. The months must be oldest first. Within
// a month, Chess.com lists the newest game first in PGN and last in JSON, so the
// PGN months are reversed to keep one order in the whole file. The result is nil
// if there are no games.
func combineMonths(months [][]byte, format string) ([]byte, error) {
	if format != "json" {
		var withGames [][]byte
		for _, month := range slices.Backward(months) {
			if len(bytes.TrimSpace(month)) > 0 {
				withGames = append(withGames, month)
			}
		}
		if len(withGames) == 0 {
			return nil, nil
		}
		return append(bytes.Join(withGames, []byte("\n")), '\n'), nil
	}

	all := monthlyGames{Games: []json.RawMessage{}}
	for _, data := range months {
		var month monthlyGames
		if err := json.Unmarshal(data, &month); err != nil {
			return nil, fmt.Errorf("parsing games: %w", err)
		}
		all.Games = append(all.Games, month.Games...)
	}
	if len(all.Games) == 0 {
		return nil, nil
	}
	combined, err := json.Marshal(all)
	if err != nil {
		return nil, fmt.Errorf("encoding games: %w", err)
	}
	return append(combined, '\n'), nil
}

// fetchMonth downloads one month and selects the games that the config asks for.
// The number of games is known only if there is something to select, else -1.
func (d *Downloader) fetchMonth(archiveURL string, config DownloadConfig) (data []byte, games int, err error) {
	if !config.Standard && !config.filtered() {
		data, err = d.fetchArchive(d.buildDownloadURL(archiveURL, config.Format), config.Format)
		return data, -1, err
	}

	// Only the JSON document names the rules of every game. The PGN of some
	// variants, such as odds chess, has no Variant tag.
	data, err = d.fetchArchive(archiveURL, "json")
	if err != nil {
		return nil, 0, err
	}
	return selectGames(data, config)
}

// game has the fields of a Chess.com game that the options use.
type game struct {
	PGN       string `json:"pgn"`
	Rules     string `json:"rules"`
	EndTime   int64  `json:"end_time"` // Unix seconds
	Rated     bool   `json:"rated"`
	TimeClass string `json:"time_class"`
	White     player `json:"white"`
	Black     player `json:"black"`
}

type player struct {
	Username string `json:"username"`
}

// matches reports whether the game passes the filters of the config.
func (g *game) matches(c *DownloadConfig) bool {
	color, opponent := "white", g.Black.Username
	if !strings.EqualFold(g.White.Username, c.Player) {
		color, opponent = "black", g.White.Username
	}
	end := g.EndTime * 1000
	return (c.Since == 0 || end >= c.Since) &&
		(c.Until == 0 || end < c.Until) &&
		(c.Vs == "" || strings.EqualFold(opponent, c.Vs)) &&
		(c.Color == "" || color == c.Color) &&
		(c.Rated == "" || g.Rated == (c.Rated == "true")) &&
		(len(c.Types) == 0 || slices.Contains(c.Types, g.TimeClass))
}

// selectGames removes variant games and games that do not pass the filters from
// a JSON month. It returns the other games in the format of the config.
func selectGames(data []byte, config DownloadConfig) (selected []byte, count int, err error) {
	var month monthlyGames
	if err := json.Unmarshal(data, &month); err != nil {
		return nil, 0, fmt.Errorf("parsing games: %w", err)
	}

	kept := monthlyGames{Games: []json.RawMessage{}}
	var pgns []string
	variants := 0
	for _, raw := range month.Games {
		var g game
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, 0, fmt.Errorf("parsing game: %w", err)
		}
		if config.Standard && g.Rules != "chess" {
			variants++
			continue
		}
		if !g.matches(&config) {
			continue
		}
		kept.Games = append(kept.Games, raw)
		if g.PGN != "" {
			pgns = append(pgns, g.PGN)
		}
	}
	if variants > 0 {
		fmt.Printf("  Left out %d variant games\n", variants)
	}
	if config.filtered() {
		fmt.Printf("  %d games match\n", len(kept.Games))
	}

	if config.Format == "json" {
		selected, err = json.Marshal(kept)
		return selected, len(kept.Games), err
	}
	slices.Reverse(pgns) // the PGN endpoint lists the newest game first
	return []byte(strings.Join(pgns, "\n\n")), len(kept.Games), nil
}

func (d *Downloader) buildDownloadURL(archiveURL, format string) string {
	if format == "json" {
		return archiveURL
	}
	return archiveURL + "/pgn"
}

// fetchArchive downloads one month completely before anything is written.
func (d *Downloader) fetchArchive(url, format string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", d.userAgent)
	if format == "json" {
		req.Header.Set("Accept", "application/json")
	} else {
		req.Header.Set("Accept", "application/x-chess-pgn")
	}

	response, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusTooManyRequests {
		return nil, errRateLimited
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request returned status %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if format == "json" && !json.Valid(data) {
		return nil, fmt.Errorf("response is not valid JSON")
	}
	return data, nil
}
