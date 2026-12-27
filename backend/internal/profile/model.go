package profile

import (
	"fmt"
	"regexp"
)

// Username rules match supabase/profiles-username.sql
const (
	MinUsernameLength = 3
	MaxUsernameLength = 20
)

// allows lowercase ASCII letters, digits, _ and ., with every
// dot between two other characters: no leading, trailing or consecutive dots.
// Compiled once at startup; MustCompile panics on a bad pattern, which can
// only be a programming error here.
var usernamePattern = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)

// reservedUsernames can't be chosen
var reservedUsernames = map[string]bool{
	"anonymous":     true,
	"you":           true,
	"me":            true,
	"deleted":       true,
	"admin":         true,
	"administrator": true,
	"moderator":     true,
	"root":          true,
	"system":        true,
	"support":       true,
	"null":          true,
	"undefined":     true,
}

type Profile struct {
	Username *string `json:"username"`
	// nil when username is not chosen yet
}

type UpdateProfileRequest struct {
	Username string `json:"username"`
}

// validateUsername returns a user-facing error message if username breaks the
// rules or "" if it is acceptable.
// It expects the value the handler will store: already trimmed and lowercased
func validateUsername(username string) string {
	// The pattern only allows ASCII, where bytes and characters are the same
	// count, so len() is accurate for anything that can pass.
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return fmt.Sprintf("username must be %d to %d characters", MinUsernameLength, MaxUsernameLength)
	}

	if !usernamePattern.MatchString(username) {
		return "username can only use lowercase letters, numbers, underscores and dots, and can't start or end with a dot or have two dots in a row"
	}

	if reservedUsernames[username] {
		return "that username isn't available, please choose another"
	}

	return ""
}
