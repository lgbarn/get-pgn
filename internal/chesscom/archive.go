// Package chesscom provides a client for the Chess.com API.
package chesscom

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// archiveURLPattern matches the only archive URLs that the tool requests. The
// year and month become part of the output filename.
var archiveURLPattern = regexp.MustCompile(
	`^https://api\.chess\.com/pub/player/[A-Za-z0-9_-]+/games/([0-9]{4})/(0[1-9]|1[0-2])$`)

// Archive represents a player's game archives from Chess.com.
type Archive interface {
	// Parse parses the JSON response from the archives endpoint.
	Parse(data []byte) error
	// URLs returns the list of archive URLs.
	URLs() []string
}

// MonthlyArchives implements Archive for Chess.com's monthly archive format.
type MonthlyArchives struct {
	Archives []string `json:"archives"`
}

// Parse parses the JSON response containing archive URLs.
func (ma *MonthlyArchives) Parse(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("empty data")
	}
	if err := json.Unmarshal(data, ma); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}
	return nil
}

// URLs returns the list of archive URLs.
func (ma *MonthlyArchives) URLs() []string {
	return ma.Archives
}

// ParseArchiveURL extracts year and month from a chess.com archive URL.
// It rejects any other URL, because the URL comes from an API response.
// Example: https://api.chess.com/pub/player/magnuscarlsen/games/2024/01
func ParseArchiveURL(archive string) (year, month string, err error) {
	if archive == "" {
		return "", "", fmt.Errorf("empty archive URL")
	}

	match := archiveURLPattern.FindStringSubmatch(archive)
	if match == nil {
		return "", "", fmt.Errorf("unexpected archive URL format: %q", archive)
	}

	return match[1], match[2], nil
}

// GetLastN returns the last n elements from a slice.
// Returns an empty slice if n <= 0 or the slice is empty.
// Returns the entire slice if n >= len(slice).
func GetLastN(n int, slice []string) []string {
	if n <= 0 {
		return []string{}
	}
	if len(slice) == 0 {
		return []string{}
	}
	if n >= len(slice) {
		return slice
	}
	return slice[len(slice)-n:]
}
