package chesscom

import (
	"fmt"
	"io"
	"net/http"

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

	// Determine output filename for single file mode
	singleFilename := config.Player + config.GetExtension()

	for _, archiveURL := range urls {
		year, month, err := ParseArchiveURL(archiveURL)
		if err != nil {
			fmt.Printf("Warning: %v, skipping archive\n", err)
			result.Failed++
			continue
		}

		var filename string
		if config.SingleFile {
			filename = singleFilename
		} else {
			filename = fmt.Sprintf("%s_%s-%s%s", config.Player, year, month, config.GetExtension())
		}

		fmt.Printf("Downloading games from %s/%s for %s\n", month, year, config.Player)
		fmt.Println(filename)

		downloadURL := d.buildDownloadURL(archiveURL, config.Format)
		if err := d.downloadArchive(downloadURL, filename, config.Format, config.SingleFile); err != nil {
			fmt.Printf("Error downloading archive: %v\n", err)
			result.Failed++
			continue
		}
		result.Succeeded++
		result.Files = append(result.Files, filename)
	}

	if result.Succeeded == 0 && result.Failed > 0 {
		return result, fmt.Errorf("all %d downloads failed", result.Failed)
	}
	return result, nil
}

func (d *Downloader) buildDownloadURL(archiveURL, format string) string {
	if format == "json" {
		return archiveURL
	}
	return archiveURL + "/pgn"
}

func (d *Downloader) downloadArchive(url, filename, format string, appendMode bool) error {
	var f common.WriteSyncCloser
	var err error

	if appendMode {
		f, err = d.fileWriter.Append(filename)
	} else {
		f, err = d.fileWriter.Create(filename)
	}
	if err != nil {
		return fmt.Errorf("opening file %s: %w", filename, err)
	}
	defer f.Close()

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", d.userAgent)
	if format == "json" {
		req.Header.Set("Accept", "application/json")
	} else {
		req.Header.Set("Accept", "application/x-chess-pgn")
	}

	response, err := d.httpClient.Do(req)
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

	if _, err = io.Copy(f, response.Body); err != nil {
		return fmt.Errorf("copying response: %w", err)
	}

	if _, err = f.Write([]byte("\n")); err != nil {
		return fmt.Errorf("writing newline: %w", err)
	}

	if err := f.Sync(); err != nil {
		return fmt.Errorf("syncing file: %w", err)
	}

	return nil
}
