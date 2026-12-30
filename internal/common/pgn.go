package common

import (
	"bytes"
	"fmt"
	"time"
)

// SplitGames splits PGN text into games. Each game starts with an Event tag.
func SplitGames(pgn []byte) [][]byte {
	var games [][]byte
	for len(pgn) > 0 {
		end := bytes.Index(pgn, []byte("\n[Event ")) + 1
		if end == 0 {
			end = len(pgn)
		}
		if game := bytes.TrimSpace(pgn[:end]); len(game) > 0 {
			games = append(games, game)
		}
		pgn = pgn[end:]
	}
	return games
}

// JoinGames is the opposite of SplitGames.
func JoinGames(games [][]byte) []byte {
	var pgn []byte
	for _, game := range games {
		pgn = append(append(pgn, game...), "\n\n\n"...)
	}
	return pgn
}

// Tag returns the value of a PGN tag, or an empty string.
func Tag(game []byte, name string) string {
	start := []byte("[" + name + " \"")
	i := bytes.Index(game, append([]byte("\n"), start...)) + 1
	if i == 0 && !bytes.HasPrefix(game, start) {
		return ""
	}
	value, _, ok := bytes.Cut(game[i+len(start):], []byte("\"]"))
	if !ok {
		return ""
	}
	return string(value)
}

// NewestDate returns the latest date in the games. For each game it uses the
// first of the tags that has a valid date.
func NewestDate(games [][]byte, tags ...string) (time.Time, error) {
	var newest time.Time
	for _, game := range games {
		for _, tag := range tags {
			if date, err := time.Parse("2006.01.02", Tag(game, tag)); err == nil {
				if date.After(newest) {
					newest = date
				}
				break
			}
		}
	}
	if newest.IsZero() {
		return newest, fmt.Errorf("found no game dates")
	}
	return newest, nil
}

// MergeGames adds fresh games to old games and removes duplicates. If a game is
// in both, the fresh copy stays. The key function identifies a game.
func MergeGames[T any](old, fresh []T, key func(T) string, newestFirst bool) []T {
	seen := make(map[string]bool)
	unique := func(games []T) []T {
		var kept []T
		for _, game := range games {
			if k := key(game); !seen[k] {
				seen[k] = true
				kept = append(kept, game)
			}
		}
		return kept
	}
	fresh = unique(fresh)
	old = unique(old)
	if newestFirst {
		return append(fresh, old...)
	}
	return append(old, fresh...)
}

// CountNew returns how many games are not in old.
func CountNew[T any](games, old []T, key func(T) string) int {
	known := make(map[string]bool)
	for _, game := range old {
		known[key(game)] = true
	}
	count := 0
	for _, game := range games {
		if !known[key(game)] {
			count++
		}
	}
	return count
}
