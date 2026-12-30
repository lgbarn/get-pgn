package common

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewHTTPClient(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{"short timeout", 1 * time.Second},
		{"chess.com timeout", ChessComTimeout},
		{"lichess timeout", LichessTimeout},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewHTTPClient(tt.timeout)
			if client == nil {
				t.Error("NewHTTPClient returned nil")
			}
		})
	}
}

// roundTripFunc replaces the network in client tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// redirectClient answers the first request with a redirect to location.
func redirectClient(location string, requested *[]string) *http.Client {
	client := NewHTTPClient(time.Second).(*http.Client)
	client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		*requested = append(*requested, req.URL.String())
		if len(*requested) > 1 {
			return NewMockResponse(http.StatusOK, "games"), nil
		}
		resp := NewMockResponse(http.StatusFound, "")
		resp.Header.Set("Location", location)
		return resp, nil
	})
	return client
}

func TestNewHTTPClient_RefusesRedirectToHTTP(t *testing.T) {
	var requested []string
	client := redirectClient("http://lichess.org/games", &requested)

	_, err := client.Get("https://lichess.org/api")

	if !errors.Is(err, ErrInsecureRedirect) {
		t.Errorf("Get() error = %v, want ErrInsecureRedirect", err)
	}
	if got := strings.Join(requested, " "); got != "https://lichess.org/api" {
		t.Errorf("requested = %q, want only the first URL", got)
	}
}

func TestNewHTTPClient_FollowsRedirectToHTTPS(t *testing.T) {
	var requested []string
	client := redirectClient("https://lichess.org/games", &requested)

	resp, err := client.Get("https://lichess.org/api")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	defer resp.Body.Close()

	if got := strings.Join(requested, " "); got != "https://lichess.org/api https://lichess.org/games" {
		t.Errorf("requested = %q, want both URLs", got)
	}
}

func TestLimitedTransport(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		want     string
		tooLarge bool
	}{
		{"below limit", "1234", "1234", false},
		{"at limit", "12345", "12345", false},
		{"above limit", "123456", "12345", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: &limitedTransport{
				maxBytes: 5,
				base: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return NewMockResponse(http.StatusOK, tt.body), nil
				}),
			}}
			resp, err := client.Get("https://lichess.org/api")
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			defer resp.Body.Close()

			data, err := io.ReadAll(resp.Body)

			var maxErr *http.MaxBytesError
			if got := errors.As(err, &maxErr); got != tt.tooLarge {
				t.Errorf("ReadAll() error = %v, want size error: %v", err, tt.tooLarge)
			}
			if string(data) != tt.want {
				t.Errorf("body = %q, want %q", data, tt.want)
			}
		})
	}
}

func TestNewHTTPClient_LimitsResponseSize(t *testing.T) {
	transport, ok := NewHTTPClient(time.Second).(*http.Client).Transport.(*limitedTransport)
	if !ok {
		t.Fatal("client has no response size limit")
	}
	if transport.maxBytes != 1<<30 {
		t.Errorf("maxBytes = %d, want 1 GiB", transport.maxBytes)
	}
}

func TestMockHTTPClient(t *testing.T) {
	mock := &MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return NewMockResponse(http.StatusOK, "test response"), nil
		},
	}

	req, err := http.NewRequest("GET", "http://example.com", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := mock.Do(req)
	if err != nil {
		t.Fatalf("mock.Do() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "test response" {
		t.Errorf("body = %q, want %q", string(body), "test response")
	}
}

// serveParts sends parts of a body with a pause before each one.
func serveParts(t *testing.T, parts int, pause time.Duration) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range parts {
			fmt.Fprint(w, "x")
			w.(http.Flusher).Flush()
			select {
			case <-time.After(pause):
			case <-r.Context().Done():
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestNewIdleTimeoutHTTPClient(t *testing.T) {
	const timeout = 500 * time.Millisecond

	t.Run("long download with steady data completes", func(t *testing.T) {
		req, _ := http.NewRequest("GET", serveParts(t, 20, 50*time.Millisecond), nil)
		resp, err := NewIdleTimeoutHTTPClient(timeout).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if data, err := io.ReadAll(resp.Body); err != nil || len(data) != 20 {
			t.Errorf("ReadAll() = %d bytes, %v, want 20 bytes", len(data), err)
		}
	})

	t.Run("stalled download fails", func(t *testing.T) {
		req, _ := http.NewRequest("GET", serveParts(t, 2, time.Minute), nil)
		resp, err := NewIdleTimeoutHTTPClient(timeout).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if _, err := io.ReadAll(resp.Body); err == nil || err.Error() != "no data received for 500ms" {
			t.Errorf("ReadAll() error = %v, want idle timeout", err)
		}
	})

	t.Run("keeps the redirect and size limits", func(t *testing.T) {
		client := NewIdleTimeoutHTTPClient(timeout).(*http.Client)
		if client.CheckRedirect == nil {
			t.Error("client has no redirect check")
		}
		if _, ok := client.Transport.(*idleTimeoutTransport).base.(*limitedTransport); !ok {
			t.Error("client has no response size limit")
		}
	})
}
