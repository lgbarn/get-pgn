// Package validation provides input validation functions for chess API clients.
package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// playerPattern has the characters that Chess.com and Lichess usernames use.
// All of them are safe in URLs, filenames, and terminal output.
var playerPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ValidatePlayer checks that name is a possible player username.
// It rejects empty names and all characters that usernames cannot contain,
// which prevents path traversal and URL injection.
func ValidatePlayer(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("player name required")
	}
	if !playerPattern.MatchString(name) {
		return fmt.Errorf("invalid characters in player name")
	}
	return nil
}
