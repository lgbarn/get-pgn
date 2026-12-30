package common

import (
	"fmt"
	"time"
)

// ParseDate parses a date string (YYYY-MM-DD or YYYY/MM/DD) into Unix milliseconds.
func ParseDate(dateStr string) (int64, error) {
	if dateStr == "" {
		return 0, fmt.Errorf("empty date string")
	}

	// Try YYYY-MM-DD format
	t, err := time.Parse("2006-01-02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	// Try YYYY/MM/DD format
	t, err = time.Parse("2006/01/02", dateStr)
	if err == nil {
		return t.UTC().UnixMilli(), nil
	}

	return 0, fmt.Errorf("invalid date format: %s (use YYYY-MM-DD)", dateStr)
}
