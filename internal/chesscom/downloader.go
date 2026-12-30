package chesscom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/lgbarn/get-pgn/internal/common"
	"github.com/lgbarn/get-pgn/pkg/validation"
)

// AllMonths indicates downloading all available months.
const AllMonths = 9999

// DownloadConfig contains all configuration for downloading games.
type DownloadConfig struct {
	Player      string // Player username (validated)
	MonthsLimit int    // Number of months to download (0 or AllMonths = all)
	SingleFile  bool   // Combine all games into one file
	Format      string // "pgn" or "json"
	Standard    bool   // Leave out variant games, such as Chess960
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

	var months [][]byte // months for single file mode, written after the loop

	for _, archiveURL := range urls {
		year, month, err := ParseArchiveURL(archiveURL)
		if err != nil {
			fmt.Printf("Warning: %v, skipping archive\n", err)
			result.Failed++
			continue
		}

		fmt.Printf("Downloading games from %s/%s for %s\n", month, year, config.Player)

		data, err := d.fetchMonth(archiveURL, config)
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

		filename := fmt.Sprintf("%s_%s-%s%s", config.Player, year, month, config.GetExtension())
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
		return result, d.writeSingleFile(config, months, result)
	}
	return result, nil
}

// writeSingleFile combines the months into one file. If a month failed, it
// writes a separate partial file, so that a complete older file is not lost.
func (d *Downloader) writeSingleFile(config DownloadConfig, months [][]byte, result *common.DownloadResult) error {
	combined, err := combineMonths(months, config.Format)
	if err != nil {
		return err
	}

	filename := config.Player + config.GetExtension()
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
		target = config.Player + ".partial" + config.GetExtension()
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

// fetchMonth downloads one month and removes variant games if necessary.
func (d *Downloader) fetchMonth(archiveURL string, config DownloadConfig) ([]byte, error) {
	if !config.Standard {
		return d.fetchArchive(d.buildDownloadURL(archiveURL, config.Format), config.Format)
	}

	// Only the JSON document names the rules of every game. The PGN of some
	// variants, such as odds chess, has no Variant tag.
	data, err := d.fetchArchive(archiveURL, "json")
	if err != nil {
		return nil, err
	}
	return standardGames(data, config.Format)
}

// standardGames removes variant games from a JSON month and returns the other
// games in the given format.
func standardGames(data []byte, format string) ([]byte, error) {
	var month monthlyGames
	if err := json.Unmarshal(data, &month); err != nil {
		return nil, fmt.Errorf("parsing games: %w", err)
	}

	standard := monthlyGames{Games: []json.RawMessage{}}
	var pgns []string
	for _, raw := range month.Games {
		var game struct {
			PGN   string `json:"pgn"`
			Rules string `json:"rules"`
		}
		if err := json.Unmarshal(raw, &game); err != nil {
			return nil, fmt.Errorf("parsing game: %w", err)
		}
		if game.Rules == "chess" {
			standard.Games = append(standard.Games, raw)
			if game.PGN != "" {
				pgns = append(pgns, game.PGN)
			}
		}
	}
	if skipped := len(month.Games) - len(standard.Games); skipped > 0 {
		fmt.Printf("  Left out %d variant games\n", skipped)
	}

	if format == "json" {
		return json.Marshal(standard)
	}
	slices.Reverse(pgns) // the PGN endpoint lists the newest game first
	return []byte(strings.Join(pgns, "\n\n")), nil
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
		return nil, fmt.Errorf("rate limited (429) - wait and retry")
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
