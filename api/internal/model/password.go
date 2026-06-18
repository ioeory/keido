package model

import (
	"fmt"
	"strings"
	"unicode"
)

// ValidatePassword enforces minimum strength for new passwords.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if len(password) > 128 {
		return fmt.Errorf("password must be at most 128 characters")
	}

	var hasLower, hasUpper, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}

	if !hasLower || !hasUpper || !hasDigit {
		return fmt.Errorf("password must include uppercase, lowercase, and a number")
	}

	if strings.TrimSpace(password) != password {
		return fmt.Errorf("password must not start or end with whitespace")
	}

	return nil
}
