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
			name:          "empty archives",
			config:        DownloadConfig{Player: "player", Format: "pgn"},
			archives:      []string{},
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

const (
	janURL = "https://api.chess.com/pub/player/player/games/2024/01"
	febURL = "https://api.chess.com/pub/player/player/games/2024/02"
)

// cannedResponse is one HTTP reply. A zero status means a network error.
type cannedResponse struct {
	status int
	body   string
}

func httpWithResponses(t *testing.T, responses map[string]cannedResponse) *common.MockHTTPClient {
	t.Helper()
	return &common.MockHTTPClient{
		DoFunc: func(req *http.Request) (*http.Response, error) {
			r, ok := responses[req.URL.String()]
			if !ok {
				t.Errorf("unexpected request: %s", req.URL)
			}
			if r.status == 0 {
				return nil, fmt.Errorf("network error")
			}
			return common.NewMockResponse(r.status, r.body), nil
		},
	}
}

func filesWith(t *testing.T, name, content string) *common.MockFileWriter {
	t.Helper()
	files := common.NewMockFileWriter()
	f, err := files.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	return files
}

func assertFile(t *testing.T, files *common.MockFileWriter, name, want string) {
	t.Helper()
	f, ok := files.Files[name]
	if !ok {
		t.Fatalf("file %s does not exist", name)
	}
	if got := f.Buffer.String(); got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

func TestDownloader_Download_FailedMonthKeepsExistingFile(t *testing.T) {
	tests := []struct {
		name     string
		response cannedResponse
	}{
		{"network error", cannedResponse{}},
		{"rate limited", cannedResponse{status: http.StatusTooManyRequests}},
		{"server error", cannedResponse{status: http.StatusInternalServerError}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := filesWith(t, "player_2024-01.pgn", "old games")
			client := httpWithResponses(t, map[string]cannedResponse{janURL + "/pgn": tt.response})

			_, err := NewDownloader(client, files).Download(
				DownloadConfig{Player: "player", Format: "pgn"},
				&MonthlyArchives{Archives: []string{janURL}})

			if err == nil || err.Error() != "all 1 downloads failed" {
				t.Errorf("Download() error = %v, want 'all 1 downloads failed'", err)
			}
			assertFile(t, files, "player_2024-01.pgn", "old games")
		})
	}
}

func TestDownloader_Download_DoesNotRequestArchiveOnOtherHost(t *testing.T) {
	files := common.NewMockFileWriter()
	client := httpWithResponses(t, nil) // fails the test on any request

	_, err := NewDownloader(client, files).Download(
		DownloadConfig{Player: "player", Format: "pgn"},
		&MonthlyArchives{Archives: []string{"https://evil.example/pub/player/player/games/2024/01"}})

	if err == nil || err.Error() != "all 1 downloads failed" {
		t.Errorf("Download() error = %v, want 'all 1 downloads failed'", err)
	}
	if len(files.Files) != 0 {
		t.Errorf("files = %v, want none", files.Files)
	}
}

func TestDownloader_Download_SingleFileRerunReplacesGames(t *testing.T) {
	files := common.NewMockFileWriter()
	client := httpWithResponses(t, map[string]cannedResponse{
		janURL + "/pgn": {http.StatusOK, "jan game\n"},
		febURL + "/pgn": {http.StatusOK, "feb game\n"},
	})
	downloader := NewDownloader(client, files)
	config := DownloadConfig{Player: "player", Format: "pgn", SingleFile: true}
	archives := &MonthlyArchives{Archives: []string{janURL, febURL}}

	for run := 1; run <= 2; run++ {
		if _, err := downloader.Download(config, archives); err != nil {
			t.Fatalf("run %d: Download() error = %v", run, err)
		}
		assertFile(t, files, "player.pgn", "feb game\n\njan game\n\n") // newest first
	}
}

func TestDownloader_Download_SingleFileJSONMergesMonths(t *testing.T) {
	files := common.NewMockFileWriter()
	client := httpWithResponses(t, map[string]cannedResponse{
		janURL: {http.StatusOK, `{"games":[{"id":1},{"id":2}]}`},
		febURL: {http.StatusOK, `{"games":[{"id":3}]}`},
	})

	_, err := NewDownloader(client, files).Download(
		DownloadConfig{Player: "player", Format: "json", SingleFile: true},
		&MonthlyArchives{Archives: []string{janURL, febURL}})

	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	assertFile(t, files, "player.json", `{"games":[{"id":1},{"id":2},{"id":3}]}`+"\n")
}

func TestDownloader_Download_Standard(t *testing.T) {
	// Chess.com lists the oldest game first in JSON and last in PGN.
	const (
		game1  = `{"pgn":"game 1\n","rules":"chess"}`
		c960   = `{"pgn":"game 2\n","rules":"chess960"}`
		odds   = `{"pgn":"game 3\n","rules":"oddschess"}`
		game4  = `{"pgn":"game 4\n","rules":"chess"}`
		mixed  = `{"games":[` + game1 + "," + c960 + "," + odds + "," + game4 + `]}`
		onlyV  = `{"games":[` + c960 + `]}`
		pgnOut = "game 4\n\n\ngame 1\n\n"
	)
	tests := []struct {
		name     string
		config   DownloadConfig
		response map[string]cannedResponse
		file     string
		want     string
	}{
		{
			name:     "pgn keeps the order of the PGN endpoint",
			config:   DownloadConfig{Player: "player", Format: "pgn", Standard: true},
			response: map[string]cannedResponse{janURL: {http.StatusOK, mixed}},
			file:     "player_2024-01.pgn",
			want:     pgnOut,
		},
		{
			name:     "json",
			config:   DownloadConfig{Player: "player", Format: "json", Standard: true},
			response: map[string]cannedResponse{janURL: {http.StatusOK, mixed}},
			file:     "player_2024-01.json",
			want:     `{"games":[` + game1 + "," + game4 + "]}\n",
		},
		{
			name:     "single file",
			config:   DownloadConfig{Player: "player", Format: "pgn", SingleFile: true, Standard: true},
			response: map[string]cannedResponse{janURL: {http.StatusOK, mixed}},
			file:     "player.pgn",
			want:     pgnOut,
		},
		{
			name:     "month with only variants",
			config:   DownloadConfig{Player: "player", Format: "json", Standard: true},
			response: map[string]cannedResponse{janURL: {http.StatusOK, onlyV}},
			file:     "player_2024-01.json",
			want:     `{"games":[]}` + "\n",
		},
		{
			name:     "off keeps variants",
			config:   DownloadConfig{Player: "player", Format: "json"},
			response: map[string]cannedResponse{janURL: {http.StatusOK, mixed}},
			file:     "player_2024-01.json",
			want:     mixed + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := common.NewMockFileWriter()

			_, err := NewDownloader(httpWithResponses(t, tt.response), files).Download(
				tt.config, &MonthlyArchives{Archives: []string{janURL}})

			if err != nil {
				t.Fatalf("Download() error = %v", err)
			}
			assertFile(t, files, tt.file, tt.want)
		})
	}
}

func TestDownloader_Download_SingleFileFailedMonth(t *testing.T) {
	tests := []struct {
		name        string
		format      string
		responses   map[string]cannedResponse
		file        string
		partialFile string
		wantPartial string
	}{
		{
			name:   "pgn month with network error",
			format: "pgn",
			responses: map[string]cannedResponse{
				janURL + "/pgn": {http.StatusOK, "jan game\n"},
				febURL + "/pgn": {},
			},
			file:        "player.pgn",
			partialFile: "player.partial.pgn",
			wantPartial: "jan game\n\n",
		},
		{
			name:   "json month with invalid JSON",
			format: "json",
			responses: map[string]cannedResponse{
				janURL: {http.StatusOK, `{"games":[{"id":1}]}`},
				febURL: {http.StatusOK, `{"games":[`},
			},
			file:        "player.json",
			partialFile: "player.partial.json",
			wantPartial: `{"games":[{"id":1}]}` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := filesWith(t, tt.file, "old games")

			_, err := NewDownloader(httpWithResponses(t, tt.responses), files).Download(
				DownloadConfig{Player: "player", Format: tt.format, SingleFile: true},
				&MonthlyArchives{Archives: []string{janURL, febURL}})

			want := "1 of 2 downloads failed: " + tt.file + " was not changed, other months are in " + tt.partialFile
			if err == nil || err.Error() != want {
				t.Errorf("Download() error = %v, want %q", err, want)
			}
			assertFile(t, files, tt.file, "old games")
			assertFile(t, files, tt.partialFile, tt.wantPartial)
		})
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
		ReplaceErr: fmt.Errorf("disk full"),
		Files:      make(map[string]*common.MockWriteSyncCloser),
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

func TestDownloader_Download_SingleFileWithoutGamesKeepsExistingFile(t *testing.T) {
	const variants = `{"games":[{"pgn":"variant\\n","rules":"chess960"}]}`
	for _, format := range []string{"pgn", "json"} {
		t.Run(format, func(t *testing.T) {
			name := "player." + format
			files := filesWith(t, name, "old games")
			client := httpWithResponses(t, map[string]cannedResponse{janURL: {http.StatusOK, variants}})

			_, err := NewDownloader(client, files).Download(
				DownloadConfig{Player: "player", Format: format, SingleFile: true, Standard: true},
				&MonthlyArchives{Archives: []string{janURL}})

			if err != nil {
				t.Fatalf("Download() error = %v", err)
			}
			assertFile(t, files, name, "old games")
		})
	}
}

func TestDownloader_Download_SingleFileFailedMonthWithoutOtherGames(t *testing.T) {
	files := filesWith(t, "player.pgn", "old games")
	client := httpWithResponses(t, map[string]cannedResponse{
		janURL: {http.StatusOK, `{"games":[]}`},
		febURL: {},
	})

	_, err := NewDownloader(client, files).Download(
		DownloadConfig{Player: "player", Format: "pgn", SingleFile: true, Standard: true},
		&MonthlyArchives{Archives: []string{janURL, febURL}})

	want := "1 of 2 downloads failed: player.pgn was not changed, the other months have no games"
	if err == nil || err.Error() != want {
		t.Errorf("Download() error = %v, want %q", err, want)
	}
	assertFile(t, files, "player.pgn", "old games")
	if len(files.Files) != 1 {
		t.Errorf("files = %v, want only player.pgn", files.Files)
	}
}
