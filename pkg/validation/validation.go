// Package validation provides input validation functions for chess API clients.
package validation

import (
	"fmt"
	"strings"
)

// ValidatePlayer validates a player username for safety.
// It rejects empty names and names containing characters that could be
// used for path traversal or injection attacks.
func ValidatePlayer(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("player name required")
	}

	// Check for dangerous characters that could be used for path traversal or injection
	dangerousChars := "/\\:*?\"<>|\x00\n\r\t;"
	if strings.ContainsAny(name, dangerousChars) {
		return fmt.Errorf("invalid characters in player name")
	}

	// Check for path traversal patterns
	if strings.Contains(name, "..") || strings.Contains(name, "%2F") || strings.Contains(name, "%2f") {
		return fmt.Errorf("invalid characters in player name")
	}

	return nil
}
