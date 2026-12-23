package chesscom

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/lgbarn/get-pgn/internal/common"
)

func TestClient_GetArchives(t *testing.T) {
	tests := []struct {
		name        string
		player      string
		statusCode  int
		body        string
		wantURLs    int
		wantErr     bool
		errContains string
	}{
		{
			name:       "successful fetch",
			player:     "magnuscarlsen",
			statusCode: http.StatusOK,
			body:       `{"archives":["https://api.chess.com/pub/player/magnuscarlsen/games/2024/01","https://api.chess.com/pub/player/magnuscarlsen/games/2024/02"]}`,
			wantURLs:   2,
			wantErr:    false,
		},
		{
			name:       "empty archives",
			player:     "newplayer",
			statusCode: http.StatusOK,
			body:       `{"archives":[]}`,
			wantURLs:   0,
			wantErr:    false,
		},
		{
			name:        "player not found",
			player:      "nonexistent",
			statusCode:  http.StatusNotFound,
			body:        "",
			wantErr:     true,
			errContains: "not found",
		},
		{
			name:        "rate limited",
			player:      "player",
			statusCode:  http.StatusTooManyRequests,
			body:        "",
			wantErr:     true,
			errContains: "429",
		},
		{
			name:        "server error",
			player:      "player",
			statusCode:  http.StatusInternalServerError,
			body:        "",
			wantErr:     true,
			errContains: "500",
		},
		{
			name:        "invalid JSON",
			player:      "player",
			statusCode:  http.StatusOK,
			body:        `{invalid`,
			wantErr:     true,
			errContains: "parsing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHTTP := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					// Verify User-Agent is set
					if req.Header.Get("User-Agent") == "" {
						t.Error("User-Agent header not set")
					}
					return common.NewMockResponse(tt.statusCode, tt.body), nil
				},
			}

			client := NewClient(mockHTTP)
			archives, err := client.GetArchives(tt.player)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetArchives() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errContains != "" {
				if err == nil || !containsString(err.Error(), tt.errContains) {
					t.Errorf("error = %v, want to contain %q", err, tt.errContains)
				}
				return
			}

			if !tt.wantErr {
				if len(archives.URLs()) != tt.wantURLs {
					t.Errorf("got %d URLs, want %d", len(archives.URLs()), tt.wantURLs)
				}
			}
		})
	}
}

func TestClient_GetArchives_HTTPError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("network error")
		},
	}

	client := NewClient(mockHTTP)
	_, err := client.GetArchives("player")

	if err == nil {
		t.Error("expected error, got nil")
	}
	if !containsString(err.Error(), "HTTP request failed") {
		t.Errorf("error = %v, want to contain 'HTTP request failed'", err)
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
