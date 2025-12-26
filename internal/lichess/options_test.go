package lichess

import (
	"strings"
	"testing"
)

func TestExportOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    ExportOptions
		wantErr bool
	}{
		{"empty options", ExportOptions{}, false},
		{"valid max", ExportOptions{Max: 100}, false},
		{"valid vs", ExportOptions{Vs: "opponent"}, false},
		{"valid rated true", ExportOptions{Rated: "true"}, false},
		{"valid rated false", ExportOptions{Rated: "false"}, false},
		{"valid perfType", ExportOptions{PerfType: "blitz"}, false},
		{"valid color white", ExportOptions{Color: "white"}, false},
		{"valid color black", ExportOptions{Color: "black"}, false},
		{"valid sort dateAsc", ExportOptions{Sort: "dateAsc"}, false},
		{"valid sort dateDesc", ExportOptions{Sort: "dateDesc"}, false},
		{"invalid vs", ExportOptions{Vs: "user/name"}, true},
		{"invalid rated", ExportOptions{Rated: "yes"}, true},
		{"invalid perfType", ExportOptions{PerfType: "invalid"}, true},
		{"invalid color", ExportOptions{Color: "red"}, true},
		{"invalid sort", ExportOptions{Sort: "random"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePerfType(t *testing.T) {
	tests := []struct {
		name     string
		perfType string
		wantErr  bool
	}{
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
		{"empty", "", true},
		{"invalid", "invalid", true},
		{"Blitz uppercase", "Blitz", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePerfType(tt.perfType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePerfType(%q) error = %v, wantErr %v", tt.perfType, err, tt.wantErr)
			}
		})
	}
}

func TestValidateColor(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		wantErr bool
	}{
		{"white", "white", false},
		{"black", "black", false},
		{"red", "red", true},
		{"empty", "", true},
		{"White uppercase", "White", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateColor(tt.color)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateColor(%q) error = %v, wantErr %v", tt.color, err, tt.wantErr)
			}
		})
	}
}

func TestValidateSort(t *testing.T) {
	tests := []struct {
		name    string
		sort    string
		wantErr bool
	}{
		{"dateAsc", "dateAsc", false},
		{"dateDesc", "dateDesc", false},
		{"random", "random", true},
		{"empty", "", true},
		{"DateAsc uppercase", "DateAsc", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSort(tt.sort)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSort(%q) error = %v, wantErr %v", tt.sort, err, tt.wantErr)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
		wantErr bool
	}{
		{"valid YYYY-MM-DD", "2024-01-15", false},
		{"valid YYYY/MM/DD", "2024/01/15", false},
		{"empty", "", true},
		{"invalid format", "01-15-2024", true},
		{"invalid date", "2024-13-01", true},
		{"partial date", "2024-01", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDate(tt.dateStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDate(%q) error = %v, wantErr %v", tt.dateStr, err, tt.wantErr)
			}
		})
	}
}

func TestParseDate_Values(t *testing.T) {
	// Test specific date value
	ms, err := ParseDate("2024-01-01")
	if err != nil {
		t.Fatalf("ParseDate() error = %v", err)
	}
	// 2024-01-01 00:00:00 UTC in milliseconds
	expected := int64(1704067200000)
	if ms != expected {
		t.Errorf("ParseDate() = %d, want %d", ms, expected)
	}
}

func TestBuildAPIURL(t *testing.T) {
	tests := []struct {
		name   string
		player string
		opts   ExportOptions
		want   string
	}{
		{
			name:   "no options",
			player: "DrNykterstein",
			opts:   ExportOptions{},
			want:   "https://lichess.org/api/games/user/DrNykterstein",
		},
		{
			name:   "with max",
			player: "user",
			opts:   ExportOptions{Max: 100},
			want:   "https://lichess.org/api/games/user/user?max=100",
		},
		{
			name:   "with perfType",
			player: "user",
			opts:   ExportOptions{PerfType: "blitz"},
			want:   "https://lichess.org/api/games/user/user?perfType=blitz",
		},
		{
			name:   "with multiple options",
			player: "user",
			opts:   ExportOptions{Max: 50, PerfType: "rapid", Color: "white"},
			want:   "", // Just check it contains the params
		},
		{
			name:   "with clocks and evals",
			player: "user",
			opts:   ExportOptions{Clocks: true, Evals: true},
			want:   "", // Just check it contains the params
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildAPIURL(tt.player, tt.opts)
			if tt.want != "" {
				if got != tt.want {
					t.Errorf("BuildAPIURL() = %q, want %q", got, tt.want)
				}
			} else {
				// For complex cases, check that URL contains expected params
				if tt.opts.Max > 0 && !strings.Contains(got, "max=") {
					t.Errorf("URL missing max param: %q", got)
				}
				if tt.opts.PerfType != "" && !strings.Contains(got, "perfType=") {
					t.Errorf("URL missing perfType param: %q", got)
				}
				if tt.opts.Color != "" && !strings.Contains(got, "color=") {
					t.Errorf("URL missing color param: %q", got)
				}
				if tt.opts.Clocks && !strings.Contains(got, "clocks=true") {
					t.Errorf("URL missing clocks param: %q", got)
				}
				if tt.opts.Evals && !strings.Contains(got, "evals=true") {
					t.Errorf("URL missing evals param: %q", got)
				}
			}
		})
	}
}
