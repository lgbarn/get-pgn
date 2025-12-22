package main

import (
	"strings"
	"testing"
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
