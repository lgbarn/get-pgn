// Package common provides shared infrastructure for chess API clients.
package common

import (
	"errors"
	"net/http"
	"time"
)

// HTTPClient defines the interface for HTTP operations.
// It matches the signature of (*http.Client).Do for easy testing.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// ErrInsecureRedirect means that a server redirected a request to a URL that
// does not use HTTPS.
var ErrInsecureRedirect = errors.New("refusing redirect to a URL without HTTPS")

// maxResponseBytes limits the memory that one response can use. Downloads are
// held in memory until they are complete.
const maxResponseBytes = 1 << 30 // 1 GiB

// NewHTTPClient creates a new HTTP client with the specified timeout. The
// client limits the response size and follows redirects only to HTTPS URLs:
// Go keeps the Authorization header when the host stays the same.
func NewHTTPClient(timeout time.Duration) HTTPClient {
	return &http.Client{
		Timeout:       timeout,
		Transport:     &limitedTransport{base: http.DefaultTransport, maxBytes: maxResponseBytes},
		CheckRedirect: checkRedirect,
	}
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "https" {
		return ErrInsecureRedirect
	}
	if len(via) >= 10 { // the net/http default, which CheckRedirect replaces
		return errors.New("stopped after 10 redirects")
	}
	return nil
}

// limitedTransport makes reads fail after maxBytes of a response body.
type limitedTransport struct {
	base     http.RoundTripper
	maxBytes int64
}

// RoundTrip implements http.RoundTripper.
func (t *limitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	resp.Body = http.MaxBytesReader(nil, resp.Body, t.maxBytes)
	return resp, nil
}

// ChessComTimeout is the default timeout for Chess.com API requests.
const ChessComTimeout = 2 * time.Minute

// LichessTimeout is the default timeout for Lichess API requests (longer for large downloads).
const LichessTimeout = 10 * time.Minute

// ChessComUserAgent is the User-Agent header required by Chess.com API.
const ChessComUserAgent = "get-pgn/1.0 (github.com/lgbarn/get-pgn)"
