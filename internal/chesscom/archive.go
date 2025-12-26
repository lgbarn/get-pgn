// Package chesscom provides a client for the Chess.com API.
package chesscom

import (
	"encoding/json"
	"fmt"
	"strings"
)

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
// Example: https://api.chess.com/pub/player/magnuscarlsen/games/2024/01
func ParseArchiveURL(archive string) (year, month string, err error) {
	if archive == "" {
		return "", "", fmt.Errorf("empty archive URL")
	}

	parts := strings.Split(archive, "/")
	if len(parts) < 9 {
		return "", "", fmt.Errorf("unexpected archive URL format: %s", archive)
	}

	return parts[7], parts[8], nil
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
