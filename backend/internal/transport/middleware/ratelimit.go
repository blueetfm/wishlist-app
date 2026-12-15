package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
)

// idleTTL is how long a user's limiter is kept after their last request.
const idleTTL = 10 * time.Minute

type userLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter limits requests per authenticated user with a token bucket:
// each user may make `burst` requests at once, refilled at `every` per
// request. State is in-memory, so limits are per server instance.
type RateLimiter struct {
	every time.Duration
	burst int

	mu    sync.Mutex
	users map[string]*userLimiter
	swept time.Time
}

// NewRateLimiter constructs a RateLimiter allowing burst requests at once
// and one more every `every` after that.
func NewRateLimiter(every time.Duration, burst int) *RateLimiter {
	return &RateLimiter{
		every: every,
		burst: burst,
		users: make(map[string]*userLimiter),
		swept: time.Now(),
	}
}

// allow reports whether userID may make a request now.
func (rl *RateLimiter) allow(userID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	// Drop idle users periodically so the map doesn't grow forever.
	if now.Sub(rl.swept) > idleTTL {
		for id, u := range rl.users {
			if now.Sub(u.lastSeen) > idleTTL {
				delete(rl.users, id)
			}
		}
		rl.swept = now
	}

	u, ok := rl.users[userID]
	if !ok {
		u = &userLimiter{limiter: rate.NewLimiter(rate.Every(rl.every), rl.burst)}
		rl.users[userID] = u
	}
	u.lastSeen = now
	return u.limiter.Allow()
}

// Middleware rejects requests over the limit with 429. It must run after
// RequireAuth, since limits are keyed by the authenticated user id.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserID(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
			return
		}
		if !rl.allow(userID) {
			w.Header().Set("Retry-After", "10")
			httpx.WriteError(w, http.StatusTooManyRequests, "too many requests, slow down")
			return
		}
		next.ServeHTTP(w, r)
	})
}
