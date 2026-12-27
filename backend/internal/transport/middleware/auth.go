package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// RequireAuth returns middleware (a function that takes a http.Handler - the next handler/route in the chain as input
// and also returns a http.Handler - the wrapped handler that performs the authentication check before executing the next handler)
// that verifies a Supabase Auth JWT sent as
// "Authorization: Bearer <token>" against Supabase's JWKS endpoint, and
// injects the authenticated user's id (the "sub" claim) into the request
// context. Requests without a valid token receive 401 Unauthorized.
func RequireAuth(k keyfunc.Keyfunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			tokenString, found := strings.CutPrefix(authHeader, "Bearer ")
			if !found || tokenString == "" {
				writeUnauthorized(w, "missing bearer token")
				return
			}

			token, err := jwt.Parse(tokenString, k.Keyfunc, jwt.WithValidMethods([]string{"ES256", "RS256"}))
			if err != nil || !token.Valid {
				writeUnauthorized(w, "invalid or expired token")
				return
			}

			sub, err := token.Claims.GetSubject()
			if err != nil || sub == "" {
				writeUnauthorized(w, "token missing subject claim")
				return
			}

			ctx := WithUser(r.Context(), sub, isAnonymousClaim(token.Claims))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// isAnonymousClaim reads Supabase's "is_anonymous" claim: true for users
// created by anonymous sign-in (guests). A missing or non-boolean claim
// counts as not anonymous. jwt.Parse decodes claims into jwt.MapClaims (a
// map[string]any), so this uses the two-value type assertions that return
// false instead of panicking.
func isAnonymousClaim(claims jwt.Claims) bool {
	mapClaims, ok := claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	anon, ok := mapClaims["is_anonymous"].(bool)
	return ok && anon
}

func writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// OptionalAuth behaves like RequireAuth when a valid bearer token is present,
// but also lets the request through unauthenticated (no userID in context) instead of
// rejecting it when the header is missing or invalid.
// Used for guest share endpoint(s)
func OptionalAuth(k keyfunc.Keyfunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			tokenString, found := strings.CutPrefix(authHeader, "Bearer ")
			if !found || tokenString == "" {
				next.ServeHTTP(w, r)
				return
			}

			token, err := jwt.Parse(tokenString, k.Keyfunc, jwt.WithValidMethods([]string{"ES256", "RS256"}))
			if err != nil || !token.Valid {
				next.ServeHTTP(w, r)
				return
			}

			sub, err := token.Claims.GetSubject()
			if err != nil || sub == "" {
				next.ServeHTTP(w, r)
				return
			}

			ctx := WithUser(r.Context(), sub, isAnonymousClaim(token.Claims))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
