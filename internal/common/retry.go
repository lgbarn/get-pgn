package common

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	maxAttempts = 4
	// rateLimitWait applies when a 429 response has no Retry-After header.
	// Lichess asks clients to wait a full minute.
	rateLimitWait = time.Minute
	// maxRetryAfter is the longest wait that the client accepts from a server.
	maxRetryAfter = 5 * time.Minute
)

// RetryClient repeats a request after a rate limit, a network error, or a
// temporary server error. It supports only requests without a body.
type RetryClient struct {
	Base HTTPClient
	// Buffer reads the complete body in Do, so that a connection that fails
	// during the download also causes a new attempt.
	Buffer bool
	// Sleep waits between attempts.
	Sleep func(time.Duration)
}

// Do sends the request, up to maxAttempts times. It returns the last response
// or error if no attempt is successful.
func (c *RetryClient) Do(req *http.Request) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		resp, err := c.try(req)
		wait, reason := retryWait(resp, err, attempt)
		if reason == "" || attempt == maxAttempts || req.Context().Err() != nil {
			return resp, err
		}
		if resp != nil {
			resp.Body.Close()
		}
		fmt.Printf("  %s, trying again in %s (attempt %d of %d)\n", reason, wait, attempt+1, maxAttempts)
		c.Sleep(wait)
	}
}

func (c *RetryClient) try(req *http.Request) (*http.Response, error) {
	resp, err := c.Base.Do(req)
	if err != nil || !c.Buffer || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp, nil
}

// retryWait returns how long to wait before the next attempt. The reason is
// empty if another attempt is not useful.
func retryWait(resp *http.Response, err error, attempt int) (wait time.Duration, reason string) {
	backoff := time.Second << attempt // 2, 4, 8 seconds
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.Is(err, ErrInsecureRedirect) || errors.Is(err, ErrIdleTimeout) || errors.As(err, &tooLarge) {
			return 0, ""
		}
		return backoff, "Network error"
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		wait = rateLimitWait
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > 0 {
			if seconds > int(maxRetryAfter/time.Second) {
				return 0, ""
			}
			wait = time.Duration(seconds) * time.Second
		}
		return wait, "Rate limited"
	case http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return backoff, fmt.Sprintf("Server error %d", resp.StatusCode)
	}
	return 0, ""
}
