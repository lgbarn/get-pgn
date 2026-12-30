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

func TestDownloader_DownloadGames_Standard(t *testing.T) {
	const (
		standard1 = "[Event \"Game 1\"]\n[Variant \"Standard\"]\n\n1. e4 *\n\n\n"
		position  = "[Event \"Game 2\"]\n[Variant \"From Position\"]\n\n1. d4 *\n\n\n"
		chess960  = "[Event \"Game 3\"]\n[Variant \"Chess960\"]\n\n1. c4 *\n\n\n"
		standard4 = "[Event \"Game 4\"]\n[Variant \"Standard\"]\n\n1. f4 *\n\n\n"
		all       = standard1 + position + chess960 + standard4
	)
	tests := []struct {
		name         string
		opts         ExportOptions
		wantPerfType string
		want         string
		wantGames    int
	}{
		{"on", ExportOptions{Standard: true},
			"ultraBullet,bullet,blitz,rapid,classical,correspondence", standard1 + standard4, 2},
		{"on with a standard type", ExportOptions{Standard: true, PerfType: "blitz"},
			"blitz", standard1 + standard4, 2},
		{"on with a variant type keeps the variant", ExportOptions{Standard: true, PerfType: "chess960"},
			"chess960", all, 4},
		{"off", ExportOptions{}, "", all, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					if got := req.URL.Query().Get("perfType"); got != tt.wantPerfType {
						t.Errorf("perfType = %q, want %q", got, tt.wantPerfType)
					}
					return common.NewMockResponse(http.StatusOK, all), nil
				},
			}
			files := common.NewMockFileWriter()

			result, err := NewDownloader(client, files, &MockTokenProvider{Token: "token"}).
				DownloadGames("player", tt.opts)

			if err != nil {
				t.Fatalf("DownloadGames() error = %v", err)
			}
			if got := files.Files["player_lichess.pgn"].Buffer.String(); got != tt.want {
				t.Errorf("player_lichess.pgn = %q, want %q", got, tt.want)
			}
			if result.GameCount != tt.wantGames {
				t.Errorf("GameCount = %d, want %d", result.GameCount, tt.wantGames)
			}
		})
	}
}

// Lichess can send more games than max when the request has a perfType.
func TestDownloader_DownloadGames_Max(t *testing.T) {
	const (
		position = "[Event \"Game 1\"]\n[Variant \"From Position\"]\n\n1. d4 *\n\n\n"
		game2    = "[Event \"Game 2\"]\n[Variant \"Standard\"]\n\n1. e4 *\n\n\n"
		game3    = "[Event \"Game 3\"]\n[Variant \"Standard\"]\n\n1. f4 *\n\n\n"
	)
	tests := []struct {
		name      string
		max       int
		want      string
		wantGames int
	}{
		{"no limit", 0, game2 + game3, 2},
		{"below the number of standard games", 1, game2, 1},
		{"equal to the number of standard games", 2, game2 + game3, 2},
		{"above the number of standard games", 3, game2 + game3, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return common.NewMockResponse(http.StatusOK, position+game2+game3), nil
				},
			}
			files := common.NewMockFileWriter()

			result, err := NewDownloader(client, files, &MockTokenProvider{Token: "token"}).
				DownloadGames("player", ExportOptions{Standard: true, Max: tt.max})

			if err != nil {
				t.Fatalf("DownloadGames() error = %v", err)
			}
			if got := files.Files["player_lichess.pgn"].Buffer.String(); got != tt.want {
				t.Errorf("player_lichess.pgn = %q, want %q", got, tt.want)
			}
			if result.GameCount != tt.wantGames {
				t.Errorf("GameCount = %d, want %d", result.GameCount, tt.wantGames)
			}
		})
	}
}

func TestDownloader_DownloadGames_StandardConnectionLost(t *testing.T) {
	const (
		standard = "[Event \"Game 1\"]\n[Variant \"Standard\"]\n\n1. e4 *\n\n\n"
		position = "[Event \"Game 2\"]\n[Variant \"From Position\"]\n\n1. d4 *\n\n\n"
	)
	client := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			response := common.NewMockResponse(http.StatusOK, "")
			response.Body = io.NopCloser(io.MultiReader(
				strings.NewReader(standard+position+"[Event \"Game 3\"]\n"), iotest.ErrReader(io.ErrUnexpectedEOF)))
			return response, nil
		},
	}
	files := common.NewMockFileWriter()

	_, err := NewDownloader(client, files, &MockTokenProvider{Token: "token"}).
		DownloadGames("player", ExportOptions{Standard: true})

	want := "reading response: unexpected EOF: player_lichess.pgn was not changed, 1 games are in player_lichess.partial.pgn"
	if err == nil || err.Error() != want {
		t.Errorf("DownloadGames() error = %v, want %q", err, want)
	}
	if got := files.Files["player_lichess.partial.pgn"].Buffer.String(); got != standard {
		t.Errorf("partial file = %q, want %q", got, standard)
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

func TestDownloader_DownloadGames_NoGamesKeepsExistingFile(t *testing.T) {
	for name, body := range map[string]string{
		"empty response": "",
		"only variants":  "[Event \"A\"]\n[Variant \"From Position\"]\n\n1. e4 *\n\n\n",
	} {
		t.Run(name, func(t *testing.T) {
			client := &common.MockHTTPClient{DoFunc: func(*http.Request) (*http.Response, error) {
				return common.NewMockResponse(http.StatusOK, body), nil
			}}
			files := common.NewMockFileWriter()
			if err := files.Replace("player_lichess.pgn", []byte("old games")); err != nil {
				t.Fatal(err)
			}

			_, err := NewDownloader(client, files, &MockTokenProvider{Token: "token"}).
				DownloadGames("player", ExportOptions{Standard: true})

			if err != nil {
				t.Fatalf("DownloadGames() error = %v", err)
			}
			if got := files.Files["player_lichess.pgn"].Buffer.String(); got != "old games" {
				t.Errorf("player_lichess.pgn = %q, want %q", got, "old games")
			}
		})
	}
}
