package middleware

import (
	"context"
)

type contextKey string

const (
	userIDContextKey      contextKey = "userID"
	isAnonymousContextKey contextKey = "isAnonymous"
)

// UserID extracts the authenticated Supabase user id (the JWT "sub" claim)
// from the request context. ok is false if no user is authenticated.
func UserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDContextKey).(string)
	return id, ok
}

// IsAnonymous reports whether the authenticated user is a Supabase anonymous
// (guest) user, from the JWT "is_anonymous" claim. It is false when nobody is
// authenticated, so check UserID first.
func IsAnonymous(ctx context.Context) bool {
	anon, _ := ctx.Value(isAnonymousContextKey).(bool)
	return anon
}

// WithUser returns ctx carrying the authenticated user's id and whether they
// are anonymous, for UserID and IsAnonymous to read. RequireAuth and
// OptionalAuth use it after checking the token; it is exported so handler
// tests in other packages can build an authenticated request without a JWT.
func WithUser(ctx context.Context, userID string, isAnonymous bool) context.Context {
	ctx = context.WithValue(ctx, userIDContextKey, userID)
	return context.WithValue(ctx, isAnonymousContextKey, isAnonymous)
}
