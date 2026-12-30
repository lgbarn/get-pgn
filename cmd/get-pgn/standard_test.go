package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// TestRun_StandardGamesAreTheDefault runs the complete tool with a fake network.
func TestRun_StandardGamesAreTheDefault(t *testing.T) {
	const (
		archives = `{"archives":["https://api.chess.com/pub/player/player/games/2024/01"]}`
		month    = `{"games":[{"pgn":"standard\n","rules":"chess"},{"pgn":"variant\n","rules":"chess960"}]}`

		lichessStandard = "[Event \"A\"]\n[Variant \"Standard\"]\n\n1. e4 *\n\n\n"
		lichessVariant  = "[Event \"B\"]\n[Variant \"Chess960\"]\n\n1. e4 *\n\n\n"
	)
	bodies := map[string]string{
		"/pub/player/player/games/archives":    archives,
		"/pub/player/player/games/2024/01":     month,
		"/pub/player/player/games/2024/01/pgn": "variant\n\n\nstandard\n",
		"/api/games/user/player":               lichessStandard + lichessVariant,
	}
	tests := []struct {
		name string
		args []string
		file string
		want string
	}{
		{"chesscom default", []string{"chesscom", "-p", "player"}, "player_2024-01.pgn", "standard\n\n"},
		{"chesscom off", []string{"chesscom", "-p", "player", "-standard=false"}, "player_2024-01.pgn", "variant\n\n\nstandard\n\n"},
		{"lichess default", []string{"lichess", "-p", "player"}, "player_lichess.pgn", lichessStandard},
		{"lichess off", []string{"lichess", "-p", "player", "-standard=false"}, "player_lichess.pgn", lichessStandard + lichessVariant},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("PATH", "") // do not start the 1Password CLI
			t.Setenv("LICHESS_API_TOKEN", "")
			oldTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = oldTransport })
			http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, ok := bodies[req.URL.Path]
				if !ok {
					t.Errorf("unexpected request: %s", req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
					Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			var stdout, stderr bytes.Buffer

			if code := run(tt.args, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
			}

			got, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("%s = %q, want %q", tt.file, got, tt.want)
			}
		})
	}
}

func TestRun_ChesscomFailedMonthSetsExitCode(t *testing.T) {
	t.Chdir(t.TempDir())
	oldTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		status, body := http.StatusOK, `{"games":[{"pgn":"game\n","rules":"chess"}]}`
		switch {
		case strings.HasSuffix(req.URL.Path, "/archives"):
			body = `{"archives":["https://api.chess.com/pub/player/player/games/2024/01","https://api.chess.com/pub/player/player/games/2024/02"]}`
		case strings.HasSuffix(req.URL.Path, "/02"):
			status = http.StatusInternalServerError
		}
		return &http.Response{StatusCode: status, Header: http.Header{},
			Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	var stdout, stderr bytes.Buffer

	if code := run([]string{"chesscom", "-p", "player"}, &stdout, &stderr); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if want := "Downloaded 1 archives successfully, 1 failed"; !strings.Contains(stdout.String(), want) {
		t.Errorf("stdout = %q, want to contain %q", stdout.String(), want)
	}
}
