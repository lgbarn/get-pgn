package main

import (
	"bytes"
	"strings"
	"testing"
)

// These cases all stop before the first network request.
func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"no arguments shows usage", nil, 1, "", "Usage: get-pgn <site> -p <username> [options]"},
		{"help shows usage", []string{"-h"}, 0, "Usage: get-pgn <site> -p <username> [options]", ""},
		{"version", []string{"-v"}, 0, "get-pgn version ", ""},
		{"unknown site", []string{"chess24", "-p", "player"}, 1, "", "Error: unknown site \"chess24\""},
		{"old command without a site", []string{"-p", "player"}, 1, "", "Error: name the site first"},
		{"chesscom help", []string{"chesscom", "-h"}, 0, "", "Usage: get-pgn chesscom -p <username> [options]"},
		{"lichess help", []string{"lichess", "-h"}, 0, "", "Usage: get-pgn lichess -p <username> [options]"},
		{"chesscom without player", []string{"chesscom"}, 1, "", "player name required"},
		{"lichess without player", []string{"lichess"}, 1, "", "player name required"},
		{"chesscom rejects lichess option", []string{"chesscom", "-p", "player", "-clocks"}, 1, "", "flag provided but not defined: -clocks"},
		{"lichess rejects chesscom option", []string{"lichess", "-p", "player", "-s"}, 1, "", "flag provided but not defined: -s"},
		{"extra argument", []string{"lichess", "-p", "player", "extra"}, 1, "", "unexpected argument \"extra\""},
		{"chesscom invalid format", []string{"chesscom", "-p", "player", "-f", "xml"}, 1, "", "invalid format \"xml\""},
		{"lichess invalid since date", []string{"lichess", "-p", "player", "-since", "soon"}, 1, "", "invalid -since date"},
		{"lichess invalid until date", []string{"lichess", "-p", "player", "-until", "soon"}, 1, "", "invalid -until date"},
		{"lichess negative max", []string{"lichess", "-p", "player", "-max", "-3"}, 1, "", "invalid max -3"},
		{"lichess since after until", []string{"lichess", "-p", "player", "-since", "2024-02-01", "-until", "2024-01-01"}, 1, "", "since must be earlier than until"},
		{"chesscom negative months", []string{"chesscom", "-p", "player", "-l", "-3"}, 1, "", "invalid number of months -3"},
		{"lichess invalid color", []string{"lichess", "-p", "player", "-color", "red"}, 1, "", "invalid color: red"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want to contain %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
