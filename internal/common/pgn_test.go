package common

import (
	"testing"
	"time"
)

func TestSplitAndMergeGames(t *testing.T) {
	const a, b, c = "[Event \"A\"]\n[Id \"a\"]\n\n1. e4 *", "[Event \"B\"]\n[Id \"b\"]\n\n1. d4 *", "[Event \"C\"]\n[Id \"c\"]\n\n1. c4 *"
	key := func(game []byte) string { return Tag(game, "Id") }
	old := SplitGames([]byte(b + "\n\n\n" + a + "\n\n" + a + "\n")) // a is there twice
	fresh := SplitGames([]byte(c + "\n\n" + b))

	if got, want := string(JoinGames(MergeGames(old, fresh, key, true))), c+"\n\n\n"+b+"\n\n\n"+a+"\n\n\n"; got != want {
		t.Errorf("newest first = %q, want %q", got, want)
	}
	if got, want := string(JoinGames(MergeGames(old, fresh, key, false))), a+"\n\n\n"+c+"\n\n\n"+b+"\n\n\n"; got != want {
		t.Errorf("oldest first = %q, want %q", got, want)
	}
	if got := CountNew(fresh, old, key); got != 1 {
		t.Errorf("CountNew() = %d, want 1", got)
	}
}

func TestNewestDate(t *testing.T) {
	games := SplitGames([]byte("[Event \"A\"]\n[UTCDate \"2024.03.05\"]\n\n*\n\n[Event \"B\"]\n[Date \"2024.02.01\"]\n\n*\n\n[Event \"C\"]\n[UTCDate \"????.??.??\"]\n\n*"))
	got, err := NewestDate(games, "UTCDate", "Date")
	if want := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC); err != nil || !got.Equal(want) {
		t.Errorf("NewestDate() = %v, %v, want %v", got, err, want)
	}
	if _, err := NewestDate(games[2:], "UTCDate"); err == nil {
		t.Error("NewestDate() without dates: expected error")
	}
}
