package main

import (
	"strings"
	"testing"
	"time"
)

// ============================================================
// TestGetAPIToken - 1Password and env var fallback
// ============================================================
func TestGetAPIToken(t *testing.T) {
	t.Run("from environment variable", func(t *testing.T) {
		t.Setenv("LICHESS_API_TOKEN", "test-token-123")
		token, err := getAPIToken()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token != "test-token-123" {
			t.Errorf("got %q, want %q", token, "test-token-123")
		}
	})

	t.Run("env var with whitespace trimmed", func(t *testing.T) {
		t.Setenv("LICHESS_API_TOKEN", "  token-with-spaces  \n")
		token, err := getAPIToken()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token != "token-with-spaces" {
			t.Errorf("got %q, want %q", token, "token-with-spaces")
		}
	})

	t.Run("missing token returns error", func(t *testing.T) {
		t.Setenv("LICHESS_API_TOKEN", "")
		// This test assumes 1Password is not configured or `op` command fails
		_, err := getAPIToken()
		if err == nil {
			t.Error("expected error when no token available")
		}
		if !strings.Contains(err.Error(), "API token") {
			t.Errorf("error message should mention missing token: %v", err)
		}
	})

	t.Run("empty env var is treated as missing", func(t *testing.T) {
		t.Setenv("LICHESS_API_TOKEN", "")
		_, err := getAPIToken()
		if err == nil {
			t.Error("empty env var should return error")
		}
	})
}

// ============================================================
// TestValidatePlayer - Input validation
// ============================================================
func TestValidatePlayer(t *testing.T) {
	tests := []struct {
		name    string
		player  string
		wantErr bool
	}{
		// Valid names
		{"valid lowercase", "lichess_user", false},
		{"valid with numbers", "player123", false},
		{"valid with hyphen", "chess-master", false},
		{"valid mixed case", "MagnusCarlsen", false},

		// Invalid: empty
		{"empty string", "", true},
		{"only spaces", "   ", true},

		// Invalid: dangerous characters
		{"path traversal", "../../../etc", true},
		{"shell injection", "user; rm -rf", true},
		{"forward slash", "foo/bar", true},
		{"backslash", "foo\\bar", true},
		{"pipe", "foo|bar", true},
		{"null byte", "foo\x00bar", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePlayer(tt.player)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePlayer(%q) error = %v, wantErr %v", tt.player, err, tt.wantErr)
			}
		})
	}
}

// ============================================================
// TestParseDate - Date string parsing
// ============================================================
func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Valid formats
		{"YYYY-MM-DD", "2024-01-15", false},
		{"YYYY/MM/DD", "2024/01/15", false},
		{"beginning of year", "2024-01-01", false},
		{"end of year", "2024-12-31", false},

		// Invalid formats
		{"empty string", "", true},
		{"invalid format", "01-15-2024", true},
		{"invalid month", "2024-13-01", true},
		{"invalid day", "2024-01-32", true},
		{"just year", "2024", true},
		{"text", "yesterday", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseDate(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}

	// Test specific value
	t.Run("correct timestamp", func(t *testing.T) {
		ts, err := parseDate("2024-01-15")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Should be midnight UTC on 2024-01-15
		expected := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC).UnixMilli()
		if ts != expected {
			t.Errorf("parseDate(\"2024-01-15\") = %d, want %d", ts, expected)
		}
	})
}

// ============================================================
// TestValidatePerfType - Game type validation
// ============================================================
func TestValidatePerfType(t *testing.T) {
	tests := []struct {
		name     string
		perfType string
		wantErr  bool
	}{
		// Valid types
		{"ultraBullet", "ultraBullet", false},
		{"bullet", "bullet", false},
		{"blitz", "blitz", false},
		{"rapid", "rapid", false},
		{"classical", "classical", false},
		{"correspondence", "correspondence", false},
		{"chess960", "chess960", false},
		{"crazyhouse", "crazyhouse", false},
		{"antichess", "antichess", false},
		{"atomic", "atomic", false},
		{"horde", "horde", false},
		{"kingOfTheHill", "kingOfTheHill", false},
		{"racingKings", "racingKings", false},
		{"threeCheck", "threeCheck", false},

		// Invalid types
		{"empty", "", true},
		{"invalid", "superfast", true},
		{"typo", "bulllet", true},
		{"uppercase", "BLITZ", true}, // Case sensitive
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePerfType(tt.perfType)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePerfType(%q) error = %v, wantErr %v", tt.perfType, err, tt.wantErr)
			}
		})
	}
}

// ============================================================
// TestValidateColor - Color validation
// ============================================================
func TestValidateColor(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		wantErr bool
	}{
		{"white", "white", false},
		{"black", "black", false},
		{"empty", "", true},
		{"invalid", "red", true},
		{"uppercase", "WHITE", true}, // Case sensitive
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateColor(tt.color)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateColor(%q) error = %v, wantErr %v", tt.color, err, tt.wantErr)
			}
		})
	}
}

// ============================================================
// TestValidateSort - Sort order validation
// ============================================================
func TestValidateSort(t *testing.T) {
	tests := []struct {
		name    string
		sort    string
		wantErr bool
	}{
		{"dateAsc", "dateAsc", false},
		{"dateDesc", "dateDesc", false},
		{"empty", "", true},
		{"invalid", "rating", true},
		{"uppercase", "DATEASC", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSort(tt.sort)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSort(%q) error = %v, wantErr %v", tt.sort, err, tt.wantErr)
			}
		})
	}
}

// ============================================================
// TestBuildAPIURL - URL construction with query parameters
// ============================================================
func TestBuildAPIURL(t *testing.T) {
	tests := []struct {
		name     string
		player   string
		opts     ExportOptions
		contains []string // Substrings that should be in URL
	}{
		{
			name:   "basic URL",
			player: "DrNykterstein",
			opts:   ExportOptions{},
			contains: []string{
				"https://lichess.org/api/games/user/DrNykterstein",
			},
		},
		{
			name:   "with max games",
			player: "user",
			opts:   ExportOptions{Max: 100},
			contains: []string{
				"max=100",
			},
		},
		{
			name:   "with rated filter",
			player: "user",
			opts:   ExportOptions{Rated: "true"},
			contains: []string{
				"rated=true",
			},
		},
		{
			name:   "with perfType",
			player: "user",
			opts:   ExportOptions{PerfType: "blitz"},
			contains: []string{
				"perfType=blitz",
			},
		},
		{
			name:   "with color",
			player: "user",
			opts:   ExportOptions{Color: "white"},
			contains: []string{
				"color=white",
			},
		},
		{
			name:   "with opponent",
			player: "user",
			opts:   ExportOptions{Vs: "opponent"},
			contains: []string{
				"vs=opponent",
			},
		},
		{
			name:   "with timestamps",
			player: "user",
			opts:   ExportOptions{Since: 1704067200000, Until: 1706745600000},
			contains: []string{
				"since=1704067200000",
				"until=1706745600000",
			},
		},
		{
			name:   "with PGN options",
			player: "user",
			opts:   ExportOptions{Clocks: true, Evals: true, Opening: true},
			contains: []string{
				"clocks=true",
				"evals=true",
				"opening=true",
			},
		},
		{
			name:   "with sort",
			player: "user",
			opts:   ExportOptions{Sort: "dateAsc"},
			contains: []string{
				"sort=dateAsc",
			},
		},
		{
			name:   "all options",
			player: "magnus",
			opts: ExportOptions{
				Max:      50,
				Since:    1704067200000,
				Until:    1706745600000,
				Vs:       "hikaru",
				Rated:    "true",
				PerfType: "bullet",
				Color:    "white",
				Analysed: true,
				Clocks:   true,
				Evals:    true,
				Opening:  true,
				Ongoing:  false,
				Sort:     "dateDesc",
			},
			contains: []string{
				"max=50",
				"since=1704067200000",
				"until=1706745600000",
				"vs=hikaru",
				"rated=true",
				"perfType=bullet",
				"color=white",
				"analysed=true",
				"clocks=true",
				"evals=true",
				"opening=true",
				"sort=dateDesc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := buildAPIURL(tt.player, tt.opts)
			for _, substr := range tt.contains {
				if !strings.Contains(url, substr) {
					t.Errorf("buildAPIURL() = %q, missing %q", url, substr)
				}
			}
		})
	}
}
