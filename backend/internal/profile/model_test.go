package profile

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Table test of the username rules (same as supabase/profiles-username.sql,
// plus the reserved names)
func Test_ValidateUsername(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		username string
		ok       bool
	}{
		{name: "simple", username: "ada", ok: true},
		{name: "digits underscore and dot", username: "ada_l.1815", ok: true},
		{name: "exactly 3", username: "abc", ok: true},
		{name: "exactly 20", username: strings.Repeat("a", MaxUsernameLength), ok: true},
		{name: "too short", username: "ab", ok: false},
		{name: "too long", username: strings.Repeat("a", MaxUsernameLength+1), ok: false},
		{name: "empty", username: "", ok: false},
		{name: "uppercase (handler lowercases first)", username: "Ada", ok: false},
		{name: "space", username: "ada l", ok: false},
		{name: "hyphen", username: "ada-l", ok: false},
		{name: "non-ascii letter", username: "josé", ok: false},
		{name: "leading dot", username: ".ada", ok: false},
		{name: "trailing dot", username: "ada.", ok: false},
		{name: "double dot", username: "a..da", ok: false},
		{name: "reserved", username: "anonymous", ok: false},
		{name: "reserved: comment label", username: "you", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			msg := validateUsername(tt.username)
			if tt.ok {
				assert.Empty(t, msg)
			} else {
				assert.NotEmpty(t, msg)
			}
		})
	}
}
