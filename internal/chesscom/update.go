package chesscom

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/lgbarn/get-pgn/internal/common"
)

func monthName(player, year, month string) string {
	return fmt.Sprintf("%s_%s-%s", player, year, month)
}

// monthOf returns the start of the month of an archive and of the next month.
func monthOf(archiveURL string) (start, end time.Time, err error) {
	year, month, err := ParseArchiveURL(archiveURL)
	if err != nil {
		return start, end, err
	}
	start, err = time.Parse("2006-01", year+"-"+month)
	return start, start.AddDate(0, 1, 0), err
}

// monthsBetween removes the archives that cannot have games between since and
// until (Unix milliseconds, 0 = no limit). It keeps invalid URLs, which
// Download reports.
func monthsBetween(urls []string, since, until int64) []string {
	var kept []string
	for _, u := range urls {
		start, end, err := monthOf(u)
		if err == nil {
			if since > 0 && end.Add(archiveMargin).UnixMilli() <= since {
				continue
			}
			if until > 0 && start.Add(-archiveMargin).UnixMilli() >= until {
				continue
			}
		}
		kept = append(kept, u)
	}
	return kept
}

// monthsToRefresh removes the archives that already have a complete file. A
// file is complete if it was written after the end of its month. The newest
// file is always downloaded again, because a copied file can have a wrong time.
func (d *Downloader) monthsToRefresh(config DownloadConfig, urls []string) ([]string, error) {
	complete := make([]bool, len(urls))
	newestFile := -1
	for i, u := range urls {
		year, month, err := ParseArchiveURL(u)
		if err != nil {
			continue // Download reports it
		}
		_, end, err := monthOf(u)
		if err != nil {
			continue
		}
		modified, err := d.fileWriter.ModTime(config.path(monthName(config.Player, year, month)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		newestFile = i
		complete[i] = !modified.Before(end.Add(archiveMargin))
	}

	var refresh []string
	for i, u := range urls {
		if !complete[i] || i == newestFile {
			refresh = append(refresh, u)
		}
	}
	if skipped := len(urls) - len(refresh); skipped > 0 {
		fmt.Printf("Skipping %d months that are already complete\n", skipped)
	}
	return refresh, nil
}

// monthsAfterFile returns the archives that can have games that are not in the
// single file, and the content of that file. Without a file, it returns all.
func (d *Downloader) monthsAfterFile(config DownloadConfig, urls []string) ([]string, []byte, error) {
	filename := config.path(config.Player)
	old, err := d.fileWriter.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(strings.TrimSpace(string(old))) == 0) {
		return urls, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	newest, err := newestGame(old, config.Format)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot update %s: %w", filename, err)
	}
	fmt.Printf("Updating %s, newest game is from %s\n", filename, newest.Format(time.DateOnly))
	return monthsBetween(urls, newest.UnixMilli(), 0), old, nil
}

// jsonGame has the fields that identify and sort a game in a JSON file.
type jsonGame struct {
	URL     string `json:"url"`
	EndTime int64  `json:"end_time"`
}

func newestGame(data []byte, format string) (time.Time, error) {
	if format != "json" {
		return common.NewestDate(common.SplitGames(data), "EndDate", "UTCDate", "Date")
	}
	var file struct {
		Games []jsonGame `json:"games"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return time.Time{}, err
	}
	var newest int64
	for _, g := range file.Games {
		newest = max(newest, g.EndTime)
	}
	if newest == 0 {
		return time.Time{}, fmt.Errorf("found no game dates")
	}
	return time.Unix(newest, 0).UTC(), nil
}

// mergeFile adds the games in fresh to the games in old. Both have the same
// format. It returns the new content and the number of games that were added.
func mergeFile(old, fresh []byte, format string) (merged []byte, added int, err error) {
	if format != "json" {
		oldGames := common.SplitGames(old)
		games := common.MergeGames(oldGames, common.SplitGames(fresh), pgnKey, true)
		return common.JoinGames(games), common.CountNew(games, oldGames, pgnKey), nil
	}
	var oldFile, freshFile monthlyGames
	if err := json.Unmarshal(old, &oldFile); err != nil {
		return nil, 0, err
	}
	if err := json.Unmarshal(fresh, &freshFile); err != nil {
		return nil, 0, err
	}
	games := common.MergeGames(oldFile.Games, freshFile.Games, jsonKey, false)
	merged, err = json.Marshal(monthlyGames{Games: games})
	return append(merged, '\n'), common.CountNew(games, oldFile.Games, jsonKey), err
}

func pgnKey(game []byte) string {
	if link := common.Tag(game, "Link"); link != "" {
		return link
	}
	return string(game)
}

func jsonKey(raw json.RawMessage) string {
	var g jsonGame
	if err := json.Unmarshal(raw, &g); err != nil || g.URL == "" {
		return string(raw)
	}
	return g.URL
}
