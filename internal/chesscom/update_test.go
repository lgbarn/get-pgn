package chesscom

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lgbarn/get-pgn/internal/common"
)

const marURL = "https://api.chess.com/pub/player/player/games/2024/03"

func day(month time.Month, d int) time.Time { return time.Date(2024, month, d, 0, 0, 0, 0, time.UTC) }

// testGame returns a game as PGN and as JSON.
func testGame(id string, end time.Time, extra string) (pgn, json string) {
	pgn = fmt.Sprintf("[Event \"%s\"]\n[EndDate \"%s\"]\n[Link \"%s\"]\n\n1. e4 *", id, end.Format("2006.01.02"), id)
	json = fmt.Sprintf(`{"url":%q,"pgn":%q,"end_time":%d,"rules":"chess"%s}`, id, pgn+"\n", end.Unix(), extra)
	return pgn, json
}

func month(games ...string) cannedResponse {
	return cannedResponse{http.StatusOK, `{"games":[` + strings.Join(games, ",") + `]}`}
}

func TestDownload_Filters(t *testing.T) {
	players := func(white, black, class string, rated bool) string {
		return fmt.Sprintf(`,"white":{"username":%q},"black":{"username":%q},"time_class":%q,"rated":%v`, white, black, class, rated)
	}
	_, a := testGame("a", day(1, 10), players("Player", "Ann", "blitz", true))
	_, b := testGame("b", day(1, 20), players("bob", "player", "rapid", false))
	_, c := testGame("c", day(1, 30), players("ANN", "Player", "bullet", true))

	tests := []struct {
		name   string
		config DownloadConfig
		want   []string
	}{
		{"since includes the day", DownloadConfig{Since: day(1, 20).UnixMilli()}, []string{b, c}},
		{"until excludes the day", DownloadConfig{Until: day(1, 20).UnixMilli()}, []string{a}},
		{"opponent in any case", DownloadConfig{Vs: "ann"}, []string{a, c}},
		{"white", DownloadConfig{Color: "white"}, []string{a}},
		{"black", DownloadConfig{Color: "black"}, []string{b, c}},
		{"rated", DownloadConfig{Rated: "true"}, []string{a, c}},
		{"casual", DownloadConfig{Rated: "false"}, []string{b}},
		{"two types", DownloadConfig{Types: []string{"blitz", "rapid"}}, []string{a, b}},
		{"combined", DownloadConfig{Vs: "Ann", Color: "black"}, []string{c}},
		{"no match writes no file", DownloadConfig{Vs: "Zoe"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.config.Player, tt.config.Format = "player", "json"
			tt.config.OutputDir = "games"
			files := common.NewMockFileWriter()
			client := httpWithResponses(t, map[string]cannedResponse{janURL: month(a, b, c)})

			if _, err := NewDownloader(client, files).Download(tt.config, &MonthlyArchives{Archives: []string{janURL}}); err != nil {
				t.Fatal(err)
			}
			if tt.want == nil {
				if len(files.Files) != 0 {
					t.Errorf("files = %v, want none", files.Files)
				}
				return
			}
			assertFile(t, files, "games/player_2024-01.json", month(tt.want...).body+"\n")
		})
	}
}

func TestDownload_DateFilterSkipsOtherMonths(t *testing.T) {
	_, feb := testGame("feb", day(2, 10), "")
	client := httpWithResponses(t, map[string]cannedResponse{febURL: month(feb)}) // fails on other requests

	_, err := NewDownloader(client, common.NewMockFileWriter()).Download(
		DownloadConfig{Player: "player", Since: day(2, 5).UnixMilli(), Until: day(2, 20).UnixMilli()},
		&MonthlyArchives{Archives: []string{janURL, febURL, marURL}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidate_NewOptions(t *testing.T) {
	for want, config := range map[string]DownloadConfig{
		"invalid opponent":           {Vs: "a/b"},
		"invalid color":              {Color: "red"},
		"invalid rated":              {Rated: "yes"},
		"invalid game type":          {Types: []string{"blitz", "classical"}},
		"since must be earlier":      {Since: 2, Until: 1},
		"cannot be used with since":  {Update: true, Since: 1},
		"cannot be used with a numb": {Update: true, SingleFile: true, MonthsLimit: 2},
	} {
		config.Player = "player"
		if err := config.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Validate() error = %v, want to contain %q", err, want)
		}
	}
}

func TestDownload_UpdateSingleFile(t *testing.T) {
	janP, janJ := testGame("jan", day(1, 10), "")
	feb1P, feb1J := testGame("feb1", day(2, 10), "")
	_, feb2J := testGame("feb2", day(2, 20), "")
	feb2P, _ := testGame("feb2", day(2, 20), "")
	marP, marJ := testGame("mar", day(3, 1), "")
	sep := "\n\n\n"

	tests := []struct{ format, old, want string }{
		{"pgn", feb1P + "\n\n" + janP + "\n", marP + sep + feb2P + sep + feb1P + sep + janP + sep},
		{"json", month(janJ, feb1J).body, month(janJ, feb1J, feb2J, marJ).body + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			files := filesWith(t, "player."+tt.format, tt.old)
			// January must not be requested.
			client := httpWithResponses(t, map[string]cannedResponse{febURL: month(feb1J, feb2J), marURL: month(marJ)})
			config := DownloadConfig{Player: "player", Format: tt.format, SingleFile: true, Standard: true, Update: true}

			_, err := NewDownloader(client, files).Download(config, &MonthlyArchives{Archives: []string{janURL, febURL, marURL}})
			if err != nil {
				t.Fatal(err)
			}
			got := files.Files["player."+tt.format].Buffer.String()
			if tt.format == "json" { // feb1 is downloaded again, so only the set and order of games count
				if got != tt.want {
					t.Errorf("file = %s, want %s", got, tt.want)
				}
			} else if got != tt.want {
				t.Errorf("file = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDownload_UpdateSingleFileFailures(t *testing.T) {
	jan, _ := testGame("jan", day(1, 10), "")
	config := DownloadConfig{Player: "player", SingleFile: true, Standard: true, Update: true}
	archives := &MonthlyArchives{Archives: []string{janURL, febURL}}
	_, janJ := testGame("jan", day(1, 10), "")

	t.Run("failed month keeps the file", func(t *testing.T) {
		files := filesWith(t, "player.pgn", jan)
		client := httpWithResponses(t, map[string]cannedResponse{janURL: month(janJ), febURL: {}})
		if _, err := NewDownloader(client, files).Download(config, archives); err == nil {
			t.Error("expected error, got nil")
		}
		assertFile(t, files, "player.pgn", jan)
	})
	t.Run("file without dates keeps the file", func(t *testing.T) {
		files := filesWith(t, "player.pgn", "not a PGN file")
		client := httpWithResponses(t, nil)
		if _, err := NewDownloader(client, files).Download(config, archives); err == nil || !strings.Contains(err.Error(), "cannot update player.pgn") {
			t.Errorf("Download() error = %v", err)
		}
		assertFile(t, files, "player.pgn", "not a PGN file")
	})
}

func TestDownload_UpdateMonthlyFiles(t *testing.T) {
	tests := []struct {
		name     string
		modTimes map[string]time.Time
		want     []string // requested months
	}{
		{"no files", nil, []string{janURL, febURL, marURL}},
		{"complete month is skipped", map[string]time.Time{"01": day(2, 10), "02": day(2, 10)}, []string{febURL, marURL}},
		{"month in progress is not complete", map[string]time.Time{"01": day(1, 20), "02": day(3, 20)}, []string{janURL, febURL, marURL}},
		{"missing month is downloaded", map[string]time.Time{"01": day(5, 1), "03": day(5, 1)}, []string{febURL, marURL}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := common.NewMockFileWriter()
			files.ModTimes = map[string]time.Time{}
			for m, modified := range tt.modTimes {
				name := "player_2024-" + m + ".pgn"
				if err := files.Replace(name, []byte("old")); err != nil {
					t.Fatal(err)
				}
				files.ModTimes[name] = modified
			}
			var requested []string
			client := &common.MockHTTPClient{DoFunc: func(req *http.Request) (*http.Response, error) {
				requested = append(requested, req.URL.String())
				return common.NewMockResponse(http.StatusOK, `{"games":[]}`), nil
			}}

			_, err := NewDownloader(client, files).Download(
				DownloadConfig{Player: "player", Standard: true, Update: true},
				&MonthlyArchives{Archives: []string{janURL, febURL, marURL}})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(requested, tt.want) {
				t.Errorf("requested = %v, want %v", requested, tt.want)
			}
		})
	}
}

func TestDownload_StopsAfterRateLimit(t *testing.T) {
	calls := 0
	client := &common.MockHTTPClient{DoFunc: func(*http.Request) (*http.Response, error) {
		calls++
		return common.NewMockResponse(http.StatusTooManyRequests, ""), nil
	}}
	result, err := NewDownloader(client, common.NewMockFileWriter()).Download(
		DownloadConfig{Player: "player"}, &MonthlyArchives{Archives: []string{janURL, febURL, marURL}})
	if err == nil || result.Failed != 3 || calls != 1 {
		t.Errorf("error = %v, failed = %d, requests = %d, want error, 3, 1", err, result.Failed, calls)
	}
}
