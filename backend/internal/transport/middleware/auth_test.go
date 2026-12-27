package middleware

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

// Test reading Supabase's is_anonymous claim, including the shapes a token
// could have that must not count as a guest
func Test_IsAnonymousClaim(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims jwt.Claims
		want   bool
	}{
		{name: "guest", claims: jwt.MapClaims{"sub": "u-1", "is_anonymous": true}, want: true},
		{name: "signed-in user", claims: jwt.MapClaims{"sub": "u-1", "is_anonymous": false}, want: false},
		{name: "claim missing", claims: jwt.MapClaims{"sub": "u-1"}, want: false},
		{name: "claim not a bool", claims: jwt.MapClaims{"sub": "u-1", "is_anonymous": "true"}, want: false},
		{name: "not MapClaims", claims: &jwt.RegisteredClaims{Subject: "u-1"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, isAnonymousClaim(tt.claims))
		})
	}
}

// Test that WithUser stores both values for UserID and IsAnonymous to read
func Test_WithUser(t *testing.T) {
	t.Parallel()

	ctx := WithUser(context.Background(), "u-1", true)

	id, ok := UserID(ctx)
	assert.True(t, ok)
	assert.Equal(t, "u-1", id)
	assert.True(t, IsAnonymous(ctx))
}

// Test that IsAnonymous is false when nobody is authenticated
func Test_IsAnonymous_NoUser(t *testing.T) {
	t.Parallel()

	assert.False(t, IsAnonymous(context.Background()))
}
