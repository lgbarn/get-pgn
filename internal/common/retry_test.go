package common

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"testing"
	"testing/iotest"
	"time"
)

func TestRetryClient(t *testing.T) {
	status := func(code int, retryAfter string) func() (*http.Response, error) {
		return func() (*http.Response, error) {
			resp := NewMockResponse(code, "body")
			resp.Header.Set("Retry-After", retryAfter)
			return resp, nil
		}
	}
	fails := func(err error) func() (*http.Response, error) {
		return func() (*http.Response, error) { return nil, err }
	}
	brokenBody := func() (*http.Response, error) {
		resp := NewMockResponse(http.StatusOK, "")
		resp.Body = io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF))
		return resp, nil
	}
	network := errors.New("network error")
	const s = time.Second

	tests := []struct {
		name       string
		replies    []func() (*http.Response, error) // the last one repeats
		wantStatus int                              // 0 means an error
		wantWaits  []time.Duration
	}{
		{"success", []func() (*http.Response, error){status(200, "")}, 200, nil},
		{"not found is final", []func() (*http.Response, error){status(404, "")}, 404, nil},
		{"rate limit then success", []func() (*http.Response, error){status(429, ""), status(200, "")}, 200, []time.Duration{60 * s}},
		{"rate limit with Retry-After", []func() (*http.Response, error){status(429, "7"), status(200, "")}, 200, []time.Duration{7 * s}},
		{"Retry-After too long", []func() (*http.Response, error){status(429, "3600")}, 429, nil},
		{"rate limit does not end", []func() (*http.Response, error){status(429, "")}, 429, []time.Duration{60 * s, 60 * s, 60 * s}},
		{"server error does not end", []func() (*http.Response, error){status(503, "")}, 503, []time.Duration{2 * s, 4 * s, 8 * s}},
		{"network error then success", []func() (*http.Response, error){fails(network), status(200, "")}, 200, []time.Duration{2 * s}},
		{"connection lost during the body", []func() (*http.Response, error){brokenBody, status(200, "")}, 200, []time.Duration{2 * s}},
		{"insecure redirect is final", []func() (*http.Response, error){fails(ErrInsecureRedirect)}, 0, nil},
		{"response too large is final", []func() (*http.Response, error){fails(&http.MaxBytesError{Limit: 1})}, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var waits []time.Duration
			client := &RetryClient{
				Buffer: true,
				Sleep:  func(d time.Duration) { waits = append(waits, d) },
				Base: &MockHTTPClient{DoFunc: func(*http.Request) (*http.Response, error) {
					calls++
					return tt.replies[min(calls, len(tt.replies))-1]()
				}},
			}
			req, _ := http.NewRequest("GET", "https://lichess.org/api", nil)

			resp, err := client.Do(req)

			if (err != nil) != (tt.wantStatus == 0) {
				t.Fatalf("Do() error = %v, want status %d", err, tt.wantStatus)
			}
			if err == nil && resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if !slices.Equal(waits, tt.wantWaits) {
				t.Errorf("waits = %v, want %v", waits, tt.wantWaits)
			}
			if tt.wantStatus == 200 {
				if data, err := io.ReadAll(resp.Body); err != nil || string(data) != "body" {
					t.Errorf("body = %q, %v", data, err)
				}
			}
		})
	}
}
