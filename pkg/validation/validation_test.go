package validation

import (
	"testing"
)

func TestValidatePlayer(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Valid cases
		{"valid simple name", "magnuscarlsen", false},
		{"valid with underscore", "magnus_carlsen", false},
		{"valid with hyphen", "magnus-carlsen", false},
		{"valid with numbers", "player123", false},
		{"valid DrNykterstein", "DrNykterstein", false},

		// Empty/whitespace cases
		{"empty string", "", true},
		{"whitespace only", "   ", true},
		{"tab only", "\t", true},

		// Dangerous characters
		{"forward slash", "user/name", true},
		{"backslash", "user\\name", true},
		{"colon", "user:name", true},
		{"asterisk", "user*name", true},
		{"question mark", "user?name", true},
		{"double quote", "user\"name", true},
		{"less than", "user<name", true},
		{"greater than", "user>name", true},
		{"pipe", "user|name", true},
		{"null byte", "user\x00name", true},
		{"newline", "user\nname", true},
		{"carriage return", "user\rname", true},
		{"tab in name", "user\tname", true},
		{"semicolon", "user;name", true},

		// Characters that change the meaning of a URL
		{"fragment", "user#name", true},
		{"percent", "user%name", true},
		{"ampersand", "user&name", true},
		{"space", "user name", true},
		{"single dot", "user.name", true},

		// Characters that can change terminal output
		{"escape character", "user\x1b[2Jname", true},
		{"non-ASCII letter", "us\xd0\xb5r", true}, // Cyrillic letter in UTF-8

		// Path traversal patterns
		{"path traversal dots", "../etc/passwd", true},
		{"path traversal in middle", "user/../etc", true},
		{"encoded slash lowercase", "user%2fname", true},
		{"encoded slash uppercase", "user%2Fname", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePlayer(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePlayer(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}
