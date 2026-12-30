// Package common provides shared infrastructure for chess API clients.
package common

import (
	"context"
	"errors"
	"fmt"
	"io"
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

// ErrIdleTimeout means that a download stopped sending data.
var ErrIdleTimeout = errors.New("no data received")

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

// NewIdleTimeoutHTTPClient creates a client for long downloads. It has the same
// limits as NewHTTPClient, but the timeout applies to the time without new data
// and not to the complete download.
func NewIdleTimeoutHTTPClient(timeout time.Duration) HTTPClient {
	return &http.Client{
		Transport: &idleTimeoutTransport{
			base:    &limitedTransport{base: http.DefaultTransport, maxBytes: maxResponseBytes},
			timeout: timeout,
		},
		CheckRedirect: checkRedirect,
	}
}

// idleTimeoutTransport cancels a request when no data arrives for timeout.
type idleTimeoutTransport struct {
	base    http.RoundTripper
	timeout time.Duration
}

// RoundTrip implements http.RoundTripper.
func (t *idleTimeoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	timer := time.AfterFunc(t.timeout, func() {
		cancel(fmt.Errorf("%w for %s", ErrIdleTimeout, t.timeout))
	})
	resp, err := t.base.RoundTrip(req.WithContext(ctx))
	if err != nil {
		if cause := context.Cause(ctx); cause != nil {
			err = cause
		}
		timer.Stop()
		cancel(nil)
		return nil, err
	}
	resp.Body = &idleTimeoutBody{ReadCloser: resp.Body, ctx: ctx, cancel: cancel, timer: timer, timeout: t.timeout}
	return resp, nil
}

// idleTimeoutBody restarts the timer each time data arrives.
type idleTimeoutBody struct {
	io.ReadCloser
	ctx     context.Context
	cancel  context.CancelCauseFunc
	timer   *time.Timer
	timeout time.Duration
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && err != io.EOF {
		if cause := context.Cause(b.ctx); cause != nil {
			err = cause
		}
	}
	if n > 0 {
		b.timer.Reset(b.timeout)
	}
	return n, err
}

func (b *idleTimeoutBody) Close() error {
	b.timer.Stop()
	err := b.ReadCloser.Close()
	b.cancel(nil)
	return err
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

// LichessTimeout is the longest time that a Lichess download can go without new
// data. Lichess sends about 20 games per second, so a large account can take
// hours, and a strict filter can cause long pauses.
const LichessTimeout = 10 * time.Minute

// ChessComUserAgent is the User-Agent header required by Chess.com API.
const ChessComUserAgent = "get-pgn/1.0 (github.com/lgbarn/get-pgn)"
