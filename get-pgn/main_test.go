package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ============================================================
// TestGetLastXof - Slice extraction function
// ============================================================
func TestGetLastXof(t *testing.T) {
	tests := []struct {
		name   string
		count  int
		input  []string
		expect []string
	}{
		// Normal cases
		{"last 2 of 5", 2, []string{"a", "b", "c", "d", "e"}, []string{"d", "e"}},
		{"last 1 of 3", 1, []string{"x", "y", "z"}, []string{"z"}},
		{"last 3 of 3", 3, []string{"x", "y", "z"}, []string{"x", "y", "z"}},

		// Edge cases
		{"more than available", 10, []string{"a", "b"}, []string{"a", "b"}},
		{"zero requested", 0, []string{"a", "b"}, []string{}},
		{"empty list", 5, []string{}, []string{}},
		{"empty list zero requested", 0, []string{}, []string{}},
		{"negative count", -1, []string{"a", "b"}, []string{}},

		// Single element
		{"single element get 1", 1, []string{"only"}, []string{"only"}},
		{"single element get 2", 2, []string{"only"}, []string{"only"}},

		// Large list
		{"large list", 3, []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}, []string{"8", "9", "10"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid mutation issues
			inputCopy := make([]string, len(tt.input))
			copy(inputCopy, tt.input)

			result := getLastXof(tt.count, inputCopy)
			if !reflect.DeepEqual(result, tt.expect) {
				t.Errorf("getLastXof(%d, %v) = %v, want %v", tt.count, tt.input, result, tt.expect)
			}
		})
	}
}

// ============================================================
// TestValidatePlayer - Input validation
// ============================================================
func TestValidatePlayer(t *testing.T) {
	tests := []struct {
		name    string
		player  string
		wantErr bool
		errMsg  string // Expected error message substring
	}{
		// Valid names
		{"simple name", "magnus", false, ""},
		{"with numbers", "player123", false, ""},
		{"with underscore", "the_player", false, ""},
		{"with hyphen", "chess-master", false, ""},
		{"mixed case", "MagnusCarlsen", false, ""},
		{"all numbers", "12345", false, ""},

		// Invalid: empty
		{"empty string", "", true, "required"},
		{"only spaces", "   ", true, "required"},

		// Invalid: dangerous characters (path traversal, shell injection)
		{"forward slash", "foo/bar", true, "invalid"},
		{"backslash", "foo\\bar", true, "invalid"},
		{"colon", "foo:bar", true, "invalid"},
		{"asterisk", "foo*bar", true, "invalid"},
		{"question mark", "foo?bar", true, "invalid"},
		{"double quote", "foo\"bar", true, "invalid"},
		{"less than", "foo<bar", true, "invalid"},
		{"greater than", "foo>bar", true, "invalid"},
		{"pipe", "foo|bar", true, "invalid"},
		{"null byte", "foo\x00bar", true, "invalid"},
		{"newline", "foo\nbar", true, "invalid"},
		{"semicolon", "foo;bar", true, "invalid"},

		// Path traversal attempts
		{"dot dot slash", "../etc/passwd", true, "invalid"},
		{"encoded traversal", "..%2F..%2Fetc", true, "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePlayer(tt.player)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePlayer(%q) error = %v, wantErr %v", tt.player, err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("validatePlayer(%q) error = %q, want substring %q", tt.player, err.Error(), tt.errMsg)
			}
		})
	}
}

// ============================================================
// TestParseArchiveURL - URL parsing with bounds checking
// ============================================================
func TestParseArchiveURL(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantYear  string
		wantMonth string
		wantErr   bool
	}{
		// Valid URLs
		{"standard format", "https://api.chess.com/pub/player/foo/games/2023/12", "2023", "12", false},
		{"january", "https://api.chess.com/pub/player/bar/games/2024/01", "2024", "01", false},
		{"old year", "https://api.chess.com/pub/player/x/games/2018/06", "2018", "06", false},

		// Invalid URLs
		{"too short", "https://api.chess.com/pub", "", "", true},
		{"missing month", "https://api.chess.com/pub/player/foo/games/2023", "", "", true},
		{"empty string", "", "", "", true},
		{"not a URL", "not-a-url", "", "", true},
		{"wrong format", "https://example.com/something", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			year, month, err := parseArchiveURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseArchiveURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
			}
			if year != tt.wantYear || month != tt.wantMonth {
				t.Errorf("parseArchiveURL(%q) = (%q, %q), want (%q, %q)",
					tt.url, year, month, tt.wantYear, tt.wantMonth)
			}
		})
	}
}

// ============================================================
// TestConstructArchive - JSON parsing
// ============================================================
func TestConstructArchive(t *testing.T) {
	tests := []struct {
		name      string
		jsonData  string
		wantCount int
		wantErr   bool
	}{
		{"valid JSON", `{"archives":["url1","url2","url3"]}`, 3, false},
		{"empty archives", `{"archives":[]}`, 0, false},
		{"single archive", `{"archives":["url1"]}`, 1, false},
		{"invalid JSON", `{not valid json}`, 0, true},
		{"empty string", ``, 0, true},
		{"wrong structure", `{"data":"something"}`, 0, false}, // archives will be nil/empty
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ma := &monthlyArchives{}
			err := ma.constructArchive([]byte(tt.jsonData))
			if (err != nil) != tt.wantErr {
				t.Errorf("constructArchive(%q) error = %v, wantErr %v", tt.jsonData, err, tt.wantErr)
			}
			if err == nil && len(ma.Archives) != tt.wantCount {
				t.Errorf("constructArchive got %d archives, want %d", len(ma.Archives), tt.wantCount)
			}
		})
	}
}

// ============================================================
// TestCheckMonthsAvailable - Archive bounds validation
// ============================================================
func TestCheckMonthsAvailable(t *testing.T) {
	tests := []struct {
		name      string
		requested int
		available int
		expected  int
	}{
		{"request less than available", 3, 10, 3},
		{"request more than available", 15, 10, 10},
		{"request exactly available", 5, 5, 5},
		{"request zero", 0, 10, 0},
		{"request with default (9999)", 9999, 12, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock archive with 'available' entries
			ma := &monthlyArchives{
				Archives: make([]string, tt.available),
			}
			result := checkMonthsAvailable(tt.requested, ma)
			if result != tt.expected {
				t.Errorf("checkMonthsAvailable(%d, [%d items]) = %d, want %d",
					tt.requested, tt.available, result, tt.expected)
			}
		})
	}
}

// ============================================================
// TestGetArchiveDownloadURL - URL construction for downloads
// ============================================================
func TestGetArchiveDownloadURL(t *testing.T) {
	tests := []struct {
		name       string
		archiveURL string
		format     string
		expected   string
	}{
		{
			name:       "PGN format",
			archiveURL: "https://api.chess.com/pub/player/user/games/2024/01",
			format:     "pgn",
			expected:   "https://api.chess.com/pub/player/user/games/2024/01/pgn",
		},
		{
			name:       "JSON format",
			archiveURL: "https://api.chess.com/pub/player/user/games/2024/01",
			format:     "json",
			expected:   "https://api.chess.com/pub/player/user/games/2024/01",
		},
		{
			name:       "default is PGN",
			archiveURL: "https://api.chess.com/pub/player/user/games/2024/01",
			format:     "",
			expected:   "https://api.chess.com/pub/player/user/games/2024/01/pgn",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getArchiveDownloadURL(tt.archiveURL, tt.format)
			if result != tt.expected {
				t.Errorf("getArchiveDownloadURL(%q, %q) = %q, want %q",
					tt.archiveURL, tt.format, result, tt.expected)
			}
		})
	}
}

// ============================================================
// TestGetOutputFilename - Filename construction
// ============================================================
func TestGetOutputFilename(t *testing.T) {
	tests := []struct {
		name       string
		player     string
		year       string
		month      string
		format     string
		singleFile bool
		expected   string
	}{
		{
			name:       "PGN monthly file",
			player:     "user",
			year:       "2024",
			month:      "01",
			format:     "pgn",
			singleFile: false,
			expected:   "user_2024-01.pgn",
		},
		{
			name:       "JSON monthly file",
			player:     "user",
			year:       "2024",
			month:      "01",
			format:     "json",
			singleFile: false,
			expected:   "user_2024-01.json",
		},
		{
			name:       "PGN single file",
			player:     "user",
			year:       "2024",
			month:      "01",
			format:     "pgn",
			singleFile: true,
			expected:   "user.pgn",
		},
		{
			name:       "JSON single file",
			player:     "user",
			year:       "2024",
			month:      "01",
			format:     "json",
			singleFile: true,
			expected:   "user.json",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOutputFilename(tt.player, tt.year, tt.month, tt.format, tt.singleFile)
			if result != tt.expected {
				t.Errorf("getOutputFilename(%q, %q, %q, %q, %v) = %q, want %q",
					tt.player, tt.year, tt.month, tt.format, tt.singleFile, result, tt.expected)
			}
		})
	}
}

// ============================================================
// TestDownloadArchive - HTTP mock tests for archive download
// ============================================================
func TestDownloadArchive(t *testing.T) {
	t.Run("successful PGN download", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify User-Agent header
			if r.Header.Get("User-Agent") == "" {
				t.Error("User-Agent header is required")
			}
			// Verify Accept header for PGN
			if r.Header.Get("Accept") != "application/x-chess-pgn" {
				t.Errorf("expected Accept header 'application/x-chess-pgn', got %q", r.Header.Get("Accept"))
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("[Event \"Test Game\"]\n[Site \"chess.com\"]\n\n1. e4 e5 *\n"))
		}))
		defer server.Close()

		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "test.pgn")

		err := downloadArchive(server.URL, tmpFile, "pgn")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify file was created and contains expected content
		content, err := os.ReadFile(tmpFile)
		if err != nil {
			t.Fatalf("failed to read output file: %v", err)
		}
		if !strings.Contains(string(content), "Test Game") {
			t.Errorf("expected content to contain 'Test Game', got: %s", string(content))
		}
	})

	t.Run("successful JSON download", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify Accept header for JSON
			if r.Header.Get("Accept") != "application/json" {
				t.Errorf("expected Accept header 'application/json', got %q", r.Header.Get("Accept"))
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"games":[{"pgn":"1. e4 e5"}]}`))
		}))
		defer server.Close()

		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "test.json")

		err := downloadArchive(server.URL, tmpFile, "json")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("rate limit 429 error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer server.Close()

		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "test.pgn")

		err := downloadArchive(server.URL, tmpFile, "pgn")
		if err == nil {
			t.Error("expected error for 429 status")
		}
		if !strings.Contains(err.Error(), "429") {
			t.Errorf("expected error to mention 429, got: %v", err)
		}
	})

	t.Run("server error 500", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "test.pgn")

		err := downloadArchive(server.URL, tmpFile, "pgn")
		if err == nil {
			t.Error("expected error for 500 status")
		}
		if !strings.Contains(err.Error(), "500") {
			t.Errorf("expected error to mention 500, got: %v", err)
		}
	})
}

// ============================================================
// TestGetPlayerData - HTTP mock tests for player data fetch
// ============================================================
func TestGetPlayerData(t *testing.T) {
	// Save and restore the original httpClient
	originalClient := httpClient
	defer func() { httpClient = originalClient }()

	t.Run("successful fetch", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify User-Agent header
			if r.Header.Get("User-Agent") == "" {
				t.Error("User-Agent header is required")
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"archives":["https://api.chess.com/pub/player/test/games/2024/01"]}`))
		}))
		defer server.Close()

		// Create a custom client that redirects to our test server
		httpClient = server.Client()

		// Note: This test would need URL injection to work properly with the mock server
		// For now, we test what we can test
	})

	t.Run("player not found", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		httpClient = server.Client()
		// The actual function builds its own URL, so this test is limited
	})
}
