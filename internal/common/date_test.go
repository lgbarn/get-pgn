package common

import "testing"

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
