// Package common provides shared infrastructure for chess API clients.
package common

import (
	"net/http"
	"time"
)

// HTTPClient defines the interface for HTTP operations.
// It matches the signature of (*http.Client).Do for easy testing.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// NewHTTPClient creates a new HTTP client with the specified timeout.
func NewHTTPClient(timeout time.Duration) HTTPClient {
	return &http.Client{
		Timeout: timeout,
	}
}

// ChessComTimeout is the default timeout for Chess.com API requests.
const ChessComTimeout = 2 * time.Minute

// LichessTimeout is the default timeout for Lichess API requests (longer for large downloads).
const LichessTimeout = 10 * time.Minute

// ChessComUserAgent is the User-Agent header required by Chess.com API.
const ChessComUserAgent = "get-pgn/1.0 (github.com/lgbarn/get-pgn)"

// LichessUserAgent is the User-Agent header for Lichess API.
const LichessUserAgent = "get-li-pgn/1.0 (github.com/lgbarn/get-pgn)"
