package lichess

import (
	"net/http"
	"strings"
	"testing"

	"github.com/lgbarn/get-pgn/internal/common"
)

func lichessGame(id, date string) string {
	return "[Event \"Rated\"]\n[Site \"https://lichess.org/" + id + "\"]\n[UTCDate \"" + date + "\"]\n[Variant \"Standard\"]\n\n1. e4 *\n\n\n"
}

func TestDownloadGames_Update(t *testing.T) {
	a, b, c := lichessGame("a", "2024.01.01"), lichessGame("b", "2024.03.01"), lichessGame("c", "2024.03.02")
	tests := []struct {
		name, sort, old, received, want string
		wantSince                       string
	}{
		{"newest first", "", b + a, c + b, c + b + a, "1706659200000"}, // 30 days before March 1
		{"oldest first", "dateAsc", a + b, b + c, a + b + c, "1706659200000"},
		{"nothing new", "", b + a, "", b + a, "1706659200000"},
		{"no file yet", "", "", c + b, c + b, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := common.NewMockFileWriter()
			if tt.old != "" {
				if err := files.Replace("games/player_lichess.pgn", []byte(tt.old)); err != nil {
					t.Fatal(err)
				}
			}
			client := &common.MockHTTPClient{DoFunc: func(req *http.Request) (*http.Response, error) {
				if got := req.URL.Query().Get("since"); got != tt.wantSince {
					t.Errorf("since = %q, want %q", got, tt.wantSince)
				}
				return common.NewMockResponse(http.StatusOK, tt.received), nil
			}}

			_, err := NewDownloader(client, files, &MockTokenProvider{Token: "token"}).DownloadGames(
				"player", ExportOptions{Update: true, Standard: true, OutputDir: "games", Sort: tt.sort})
			if err != nil {
				t.Fatal(err)
			}
			if got := files.Files["games/player_lichess.pgn"].Buffer.String(); got != tt.want {
				t.Errorf("file = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPerfTypeList(t *testing.T) {
	for perfType, wantStandard := range map[string]bool{"blitz,rapid": true, "blitz,chess960": false} {
		opts := ExportOptions{PerfType: perfType, Standard: true}
		if err := opts.Validate(); err != nil {
			t.Errorf("Validate(%q) error = %v", perfType, err)
		}
		if got := opts.standardOnly(); got != wantStandard {
			t.Errorf("standardOnly(%q) = %v, want %v", perfType, got, wantStandard)
		}
	}
	for _, perfType := range []string{"blitz,", "blitz,fast"} {
		if err := (&ExportOptions{PerfType: perfType}).Validate(); err == nil {
			t.Errorf("Validate(%q): expected error", perfType)
		}
	}
	err := (&ExportOptions{Update: true, Max: 5}).Validate()
	if err == nil || !strings.Contains(err.Error(), "update cannot be used with") {
		t.Errorf("Validate() error = %v", err)
	}
}
