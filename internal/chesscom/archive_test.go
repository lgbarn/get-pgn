package chesscom

import (
	"reflect"
	"testing"
)

func TestMonthlyArchives_Parse(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		want    []string
		wantErr bool
	}{
		{
			name: "valid JSON with archives",
			data: []byte(`{"archives":["https://api.chess.com/pub/player/user/games/2024/01","https://api.chess.com/pub/player/user/games/2024/02"]}`),
			want: []string{
				"https://api.chess.com/pub/player/user/games/2024/01",
				"https://api.chess.com/pub/player/user/games/2024/02",
			},
			wantErr: false,
		},
		{
			name:    "empty archives",
			data:    []byte(`{"archives":[]}`),
			want:    []string{},
			wantErr: false,
		},
		{
			name:    "empty data",
			data:    []byte{},
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			data:    []byte(`{invalid`),
			wantErr: true,
		},
		{
			name:    "missing archives field",
			data:    []byte(`{"other":"value"}`),
			want:    nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ma := &MonthlyArchives{}
			err := ma.Parse(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(ma.URLs(), tt.want) {
				t.Errorf("URLs() = %v, want %v", ma.URLs(), tt.want)
			}
		})
	}
}

func TestParseArchiveURL(t *testing.T) {
	tests := []struct {
		name      string
		archive   string
		wantYear  string
		wantMonth string
		wantErr   bool
	}{
		{
			name:      "valid URL",
			archive:   "https://api.chess.com/pub/player/magnuscarlsen/games/2024/01",
			wantYear:  "2024",
			wantMonth: "01",
			wantErr:   false,
		},
		{
			name:      "valid URL December",
			archive:   "https://api.chess.com/pub/player/hikaru/games/2023/12",
			wantYear:  "2023",
			wantMonth: "12",
			wantErr:   false,
		},
		{
			name:    "empty URL",
			archive: "",
			wantErr: true,
		},
		{
			name:    "invalid format - too few parts",
			archive: "https://api.chess.com/player/games",
			wantErr: true,
		},
		{
			name:    "malformed URL",
			archive: "not-a-url",
			wantErr: true,
		},
		{
			name:    "unencrypted scheme",
			archive: "http://api.chess.com/pub/player/user/games/2024/01",
			wantErr: true,
		},
		{
			name:    "other host",
			archive: "https://evil.example/pub/player/user/games/2024/01",
			wantErr: true,
		},
		{
			name:    "expected host used as user info",
			archive: "https://api.chess.com@evil.example/pub/player/user/games/2024/01",
			wantErr: true,
		},
		{
			name:    "path traversal in year",
			archive: "https://api.chess.com/pub/player/user/games/../01",
			wantErr: true,
		},
		{
			name:    "backslash in month",
			archive: "https://api.chess.com/pub/player/user/games/2024/..\\01",
			wantErr: true,
		},
		{
			name:    "month below range",
			archive: "https://api.chess.com/pub/player/user/games/2024/00",
			wantErr: true,
		},
		{
			name:    "month above range",
			archive: "https://api.chess.com/pub/player/user/games/2024/13",
			wantErr: true,
		},
		{
			name:    "extra query",
			archive: "https://api.chess.com/pub/player/user/games/2024/01?x=1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			year, month, err := ParseArchiveURL(tt.archive)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseArchiveURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if year != tt.wantYear {
					t.Errorf("year = %q, want %q", year, tt.wantYear)
				}
				if month != tt.wantMonth {
					t.Errorf("month = %q, want %q", month, tt.wantMonth)
				}
			}
		})
	}
}

func TestGetLastN(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		slice []string
		want  []string
	}{
		{
			name:  "get last 2 of 5",
			n:     2,
			slice: []string{"a", "b", "c", "d", "e"},
			want:  []string{"d", "e"},
		},
		{
			name:  "get last 3 of 3",
			n:     3,
			slice: []string{"a", "b", "c"},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "get more than available",
			n:     10,
			slice: []string{"a", "b", "c"},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "get zero",
			n:     0,
			slice: []string{"a", "b", "c"},
			want:  []string{},
		},
		{
			name:  "get negative",
			n:     -1,
			slice: []string{"a", "b", "c"},
			want:  []string{},
		},
		{
			name:  "empty slice",
			n:     5,
			slice: []string{},
			want:  []string{},
		},
		{
			name:  "nil slice",
			n:     5,
			slice: nil,
			want:  []string{},
		},
		{
			name:  "get last 1",
			n:     1,
			slice: []string{"a", "b", "c", "d", "e"},
			want:  []string{"e"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetLastN(tt.n, tt.slice)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetLastN(%d, %v) = %v, want %v", tt.n, tt.slice, got, tt.want)
			}
		})
	}
}
