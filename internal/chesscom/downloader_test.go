package chesscom

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/lgbarn/get-pgn/internal/common"
)

func TestDownloadConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  DownloadConfig
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  DownloadConfig{Player: "magnuscarlsen", Format: "pgn"},
			wantErr: false,
		},
		{
			name:    "valid json format",
			config:  DownloadConfig{Player: "hikaru", Format: "json"},
			wantErr: false,
		},
		{
			name:    "empty format defaults to pgn",
			config:  DownloadConfig{Player: "player", Format: ""},
			wantErr: false,
		},
		{
			name:    "invalid format",
			config:  DownloadConfig{Player: "player", Format: "xml"},
			wantErr: true,
		},
		{
			name:    "empty player",
			config:  DownloadConfig{Player: "", Format: "pgn"},
			wantErr: true,
		},
		{
			name:    "invalid player characters",
			config:  DownloadConfig{Player: "user/name", Format: "pgn"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDownloadConfig_GetExtension(t *testing.T) {
	tests := []struct {
		name   string
		format string
		want   string
	}{
		{"pgn format", "pgn", ".pgn"},
		{"json format", "json", ".json"},
		{"empty format", "", ".pgn"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DownloadConfig{Format: tt.format}
			if got := config.GetExtension(); got != tt.want {
				t.Errorf("GetExtension() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDownloader_Download(t *testing.T) {
	tests := []struct {
		name          string
		config        DownloadConfig
		archives      []string
		httpStatus    int
		httpBody      string
		wantSucceeded int
		wantFailed    int
		wantErr       bool
	}{
		{
			name:   "successful single download",
			config: DownloadConfig{Player: "player", Format: "pgn", MonthsLimit: 1},
			archives: []string{
				"https://api.chess.com/pub/player/player/games/2024/01",
			},
			httpStatus:    http.StatusOK,
			httpBody:      "[Event \"Test\"]\n1. e4 e5 *\n",
			wantSucceeded: 1,
			wantFailed:    0,
			wantErr:       false,
		},
		{
			name:   "multiple archives",
			config: DownloadConfig{Player: "player", Format: "pgn"},
			archives: []string{
				"https://api.chess.com/pub/player/player/games/2024/01",
				"https://api.chess.com/pub/player/player/games/2024/02",
			},
			httpStatus:    http.StatusOK,
			httpBody:      "[Event \"Test\"]\n1. e4 e5 *\n",
			wantSucceeded: 2,
			wantFailed:    0,
			wantErr:       false,
		},
		{
			name:   "months limit applied",
			config: DownloadConfig{Player: "player", Format: "pgn", MonthsLimit: 1},
			archives: []string{
				"https://api.chess.com/pub/player/player/games/2024/01",
				"https://api.chess.com/pub/player/player/games/2024/02",
				"https://api.chess.com/pub/player/player/games/2024/03",
			},
			httpStatus:    http.StatusOK,
			httpBody:      "[Event \"Test\"]\n1. e4 e5 *\n",
			wantSucceeded: 1,
			wantFailed:    0,
			wantErr:       false,
		},
		{
			name:   "rate limited",
			config: DownloadConfig{Player: "player", Format: "pgn"},
			archives: []string{
				"https://api.chess.com/pub/player/player/games/2024/01",
			},
			httpStatus:    http.StatusTooManyRequests,
			httpBody:      "",
			wantSucceeded: 0,
			wantFailed:    1,
			wantErr:       true,
		},
		{
			name:   "empty archives",
			config: DownloadConfig{Player: "player", Format: "pgn"},
			archives: []string{},
			httpStatus:    http.StatusOK,
			httpBody:      "",
			wantSucceeded: 0,
			wantFailed:    0,
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHTTP := &common.MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return common.NewMockResponse(tt.httpStatus, tt.httpBody), nil
				},
			}
			mockFiles := common.NewMockFileWriter()

			downloader := NewDownloader(mockHTTP, mockFiles)
			archive := &MonthlyArchives{Archives: tt.archives}

			result, err := downloader.Download(tt.config, archive)

			if (err != nil) != tt.wantErr {
				t.Errorf("Download() error = %v, wantErr %v", err, tt.wantErr)
			}
			if result.Succeeded != tt.wantSucceeded {
				t.Errorf("Succeeded = %d, want %d", result.Succeeded, tt.wantSucceeded)
			}
			if result.Failed != tt.wantFailed {
				t.Errorf("Failed = %d, want %d", result.Failed, tt.wantFailed)
			}
		})
	}
}

func TestDownloader_Download_SingleFile(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, "[Event \"Test\"]\n"), nil
		},
	}
	mockFiles := common.NewMockFileWriter()

	downloader := NewDownloader(mockHTTP, mockFiles)
	archive := &MonthlyArchives{
		Archives: []string{
			"https://api.chess.com/pub/player/player/games/2024/01",
			"https://api.chess.com/pub/player/player/games/2024/02",
		},
	}
	config := DownloadConfig{Player: "player", Format: "pgn", SingleFile: true}

	result, err := downloader.Download(config, archive)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	if result.Succeeded != 2 {
		t.Errorf("Succeeded = %d, want 2", result.Succeeded)
	}

	// All files should be the same filename in single file mode
	for _, f := range result.Files {
		if f != "player.pgn" {
			t.Errorf("filename = %q, want 'player.pgn'", f)
		}
	}
}

func TestDownloader_Download_ValidationError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, ""), nil
		},
	}
	mockFiles := common.NewMockFileWriter()

	downloader := NewDownloader(mockHTTP, mockFiles)
	archive := &MonthlyArchives{}

	// Invalid player
	config := DownloadConfig{Player: "", Format: "pgn"}
	_, err := downloader.Download(config, archive)
	if err == nil {
		t.Error("expected validation error, got nil")
	}
}

func TestDownloader_Download_HTTPError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("network error")
		},
	}
	mockFiles := common.NewMockFileWriter()

	downloader := NewDownloader(mockHTTP, mockFiles)
	archive := &MonthlyArchives{
		Archives: []string{"https://api.chess.com/pub/player/player/games/2024/01"},
	}
	config := DownloadConfig{Player: "player", Format: "pgn"}

	result, err := downloader.Download(config, archive)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if result.Succeeded != 0 {
		t.Errorf("Succeeded = %d, want 0", result.Succeeded)
	}
	if result.Failed != 1 {
		t.Errorf("Failed = %d, want 1", result.Failed)
	}
}

func TestDownloader_Download_FileWriteError(t *testing.T) {
	mockHTTP := &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			return common.NewMockResponse(http.StatusOK, "content"), nil
		},
	}
	mockFiles := &common.MockFileWriter{
		CreateErr: fmt.Errorf("disk full"),
		Files:     make(map[string]*common.MockWriteSyncCloser),
	}

	downloader := NewDownloader(mockHTTP, mockFiles)
	archive := &MonthlyArchives{
		Archives: []string{"https://api.chess.com/pub/player/player/games/2024/01"},
	}
	config := DownloadConfig{Player: "player", Format: "pgn"}

	result, err := downloader.Download(config, archive)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if result.Failed != 1 {
		t.Errorf("Failed = %d, want 1", result.Failed)
	}
	if !strings.Contains(err.Error(), "failed") {
		t.Errorf("error = %v, want to contain 'failed'", err)
	}
}

func TestDownloader_buildDownloadURL(t *testing.T) {
	downloader := &Downloader{}

	tests := []struct {
		name       string
		archiveURL string
		format     string
		want       string
	}{
		{
			name:       "pgn format",
			archiveURL: "https://api.chess.com/pub/player/user/games/2024/01",
			format:     "pgn",
			want:       "https://api.chess.com/pub/player/user/games/2024/01/pgn",
		},
		{
			name:       "json format",
			archiveURL: "https://api.chess.com/pub/player/user/games/2024/01",
			format:     "json",
			want:       "https://api.chess.com/pub/player/user/games/2024/01",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := downloader.buildDownloadURL(tt.archiveURL, tt.format)
			if got != tt.want {
				t.Errorf("buildDownloadURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
