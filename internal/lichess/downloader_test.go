package lichess

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/lgbarn/get-pgn/internal/common"
)

func TestDownloader_DownloadGames(t *testing.T) {
	tests := []struct {
		name        string
		player      string
		opts        ExportOptions
		token       string
		httpStatus  int
		httpBody    string
		wantGames   int
		wantErr     bool
		errContains string
	}{
		{
			name:       "successful download with games",
			player:     "testuser",
			opts:       ExportOptions{Max: 10},
			token:      "test-token",
			httpStatus: http.StatusOK,
			httpBody: `[Event "Game 1"]
[Site "https://lichess.org"]
[White "testuser"]
[Black "opponent"]
1. e4 e5 *

[Event "Game 2"]
[Site "https://lichess.org"]
[White "opponent"]
[Black "testuser"]
1. d4 d5 *
`,
			wantGames: 2,
			wantErr:   false,
		},
		{
			name:       "empty response",
			player:     "testuser",
			opts:       ExportOptions{},
			token:      "test-token",
			httpStatus: http.StatusOK,
			httpBody:   "",
			wantGames:  0,
			wantErr:    false,
		},
		{
			name:        "unauthorized",
			player:      "testuser",
			opts:        ExportOptions{},
			token:       "invalid-token",
			httpStatus:  http.StatusUnauthorized,
			wantErr:     true,
			errContains: "401",
		},
		{
			name:        "player not found",
			player:      "nonexistent",
			opts:        ExportOptions{},
			token:       "valid-token",
			httpStatus:  http.StatusNotFound,
			wantErr:     true,
			errContains: "not found",
		},
		{
			name:        "rate limited",
			player:      "testuser",
			opts:        ExportOptions{},
			token:       "valid-token",
			httpStatus:  http.StatusTooManyRequests,
			wantErr:     true,
			errContains: "429",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHTTP := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					// Verify authorization header
					auth := req.Header.Get("Authorization")
					if auth != "Bearer "+tt.token {
						t.Errorf("Authorization = %q, want 'Bearer %s'", auth, tt.token)
					}
					// Verify Accept header
					accept := req.Header.Get("Accept")
					if accept != "application/x-chess-pgn" {
						t.Errorf("Accept = %q, want 'application/x-chess-pgn'", accept)
					}
					return common.NewMockResponse(tt.httpStatus, tt.httpBody), nil
				},
			}
			mockFiles := common.NewMockFileWriter()
			mockToken := &MockTokenProvider{Token: tt.token}

			downloader := NewDownloader(mockHTTP, mockFiles, mockToken)
			result, err := downloader.DownloadGames(tt.player, tt.opts)

			if (err != nil) != tt.wantErr {
				t.Errorf("DownloadGames() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errContains != "" {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error = %q, want to contain %q", err.Error(), tt.errContains)
				}
				return
			}

			if !tt.wantErr {
				if result.GameCount != tt.wantGames {
					t.Errorf("GameCount = %d, want %d", result.GameCount, tt.wantGames)
				}
				if result.Filename != tt.player+"_lichess.pgn" {
					t.Errorf("Filename = %q, want %q", result.Filename, tt.player+"_lichess.pgn")
				}
			}
		})
	}
}

func TestDownloader_DownloadGames_ValidationErrors(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, ""), nil
		},
	}
	mockFiles := common.NewMockFileWriter()
	mockToken := &MockTokenProvider{Token: "token"}

	downloader := NewDownloader(mockHTTP, mockFiles, mockToken)

	tests := []struct {
		name        string
		player      string
		opts        ExportOptions
		errContains string
	}{
		{"empty player", "", ExportOptions{}, "player"},
		{"invalid player", "user/name", ExportOptions{}, "player"},
		{"invalid perfType", "user", ExportOptions{PerfType: "invalid"}, "performance type"},
		{"invalid color", "user", ExportOptions{Color: "red"}, "color"},
		{"invalid sort", "user", ExportOptions{Sort: "random"}, "sort"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := downloader.DownloadGames(tt.player, tt.opts)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tt.errContains)
			}
		})
	}
}

func TestDownloader_DownloadGames_TokenError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, ""), nil
		},
	}
	mockFiles := common.NewMockFileWriter()
	mockToken := &MockTokenProvider{Err: fmt.Errorf("token error")}

	downloader := NewDownloader(mockHTTP, mockFiles, mockToken)
	_, err := downloader.DownloadGames("player", ExportOptions{})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "token") {
		t.Errorf("error = %q, want to contain 'token'", err.Error())
	}
}

func TestDownloader_DownloadGames_NoTokenIsAnonymous(t *testing.T) {
	const body = "[Event \"Game 1\"]\n\n1. e4 e5 *\n"
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			if auth, ok := req.Header["Authorization"]; ok {
				t.Errorf("Authorization = %q, want no header", auth)
			}
			return common.NewMockResponse(http.StatusOK, body), nil
		},
	}
	mockFiles := common.NewMockFileWriter()
	mockToken := &MockTokenProvider{Err: ErrNoToken}

	downloader := NewDownloader(mockHTTP, mockFiles, mockToken)
	if _, err := downloader.DownloadGames("player", ExportOptions{}); err != nil {
		t.Fatalf("DownloadGames() error = %v", err)
	}
	if got := mockFiles.Files["player_lichess.pgn"].Buffer.String(); got != body {
		t.Errorf("player_lichess.pgn = %q, want %q", got, body)
	}
}

func TestDownloader_DownloadGames_ConnectionLost(t *testing.T) {
	const game1 = "[Event \"Game 1\"]\n\n1. e4 e5 *\n\n\n"
	tests := []struct {
		name        string
		received    string
		wantErr     string
		wantPartial string // empty means no partial file
	}{
		{
			name:     "before the first complete game",
			received: "[Event \"Game 1\"]\n\n1. e4",
			wantErr:  "reading response: unexpected EOF: player_lichess.pgn was not changed",
		},
		{
			name:        "during the second game",
			received:    game1 + "[Event \"Game 2\"]\n\n1. d4",
			wantErr:     "reading response: unexpected EOF: player_lichess.pgn was not changed, 1 games are in player_lichess.partial.pgn",
			wantPartial: game1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHTTP := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					response := common.NewMockResponse(http.StatusOK, "")
					response.Body = io.NopCloser(io.MultiReader(
						strings.NewReader(tt.received), iotest.ErrReader(io.ErrUnexpectedEOF)))
					return response, nil
				},
			}
			files := common.NewMockFileWriter()
			old, err := files.Create("player_lichess.pgn")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := old.Write([]byte("old games")); err != nil {
				t.Fatal(err)
			}

			_, err = NewDownloader(mockHTTP, files, &MockTokenProvider{Token: "token"}).
				DownloadGames("player", ExportOptions{})

			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("DownloadGames() error = %v, want %q", err, tt.wantErr)
			}
			if got := files.Files["player_lichess.pgn"].Buffer.String(); got != "old games" {
				t.Errorf("player_lichess.pgn = %q, want %q", got, "old games")
			}
			partial, ok := files.Files["player_lichess.partial.pgn"]
			if ok != (tt.wantPartial != "") {
				t.Fatalf("partial file exists = %v, want %v", ok, tt.wantPartial != "")
			}
			if ok && partial.Buffer.String() != tt.wantPartial {
				t.Errorf("partial file = %q, want %q", partial.Buffer.String(), tt.wantPartial)
			}
		})
	}
}

func TestDownloader_DownloadGames_HTTPError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("network error")
		},
	}
	mockFiles := common.NewMockFileWriter()
	mockToken := &MockTokenProvider{Token: "token"}

	downloader := NewDownloader(mockHTTP, mockFiles, mockToken)
	_, err := downloader.DownloadGames("player", ExportOptions{})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP request failed") {
		t.Errorf("error = %q, want to contain 'HTTP request failed'", err.Error())
	}
}

func TestDownloader_DownloadGames_FileError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, "[Event \"Test\"]"), nil
		},
	}
	mockFiles := &common.MockFileWriter{
		ReplaceErr: fmt.Errorf("disk full"),
		Files:      make(map[string]*common.MockWriteSyncCloser),
	}
	mockToken := &MockTokenProvider{Token: "token"}

	downloader := NewDownloader(mockHTTP, mockFiles, mockToken)
	_, err := downloader.DownloadGames("player", ExportOptions{})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "writing file") {
		t.Errorf("error = %q, want to contain 'writing file'", err.Error())
	}
}
