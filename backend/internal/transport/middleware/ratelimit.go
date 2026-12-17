package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
)

/* Reference: https://www.alexedwards.net/blog/how-to-rate-limit-http-requests
However, this tutorial uses global variables, while this implementation uses
local variables in structs.
*/

const (
	// idleTTL is how long a client's limiter is kept after their last request.
	idleTTL = 10 * time.Minute

	// sweepInterval is how often cleanup looks for idle clients.
	sweepInterval = time.Minute
)

// Rate limit for each client (a user, or an IP address) and the last time
// the client was seen
type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter limits requests per client with a token bucket.
// Each client gets their own bucket of `burst` tokens: every request takes one,
// and one token is added back every `every`, up to `burst`. So a client can
// make `burst` requests at once, then one per `every` after that. A request
// with no token left is rejected with 429.
//
// A client is an authenticated user (RateLimit) or, for routes that don't
// require login, an IP address (RateLimitByIP).
type RateLimiter struct {
	every time.Duration // time to add back one token
	burst int           // bucket size: the most requests allowed at once

	mu      sync.Mutex                // guards clients: requests and cleanup run concurrently
	clients map[string]*clientLimiter // one bucket per client key ("user:<id>" or "ip:<address>")

	stop     chan struct{} // closed by Stop, to end the cleanup goroutine
	stopOnce sync.Once     // so calling Stop twice doesn't panic
}

// NewRateLimiter constructs a RateLimiter allowing burst requests at once
// and one more every `every` after that.
// It starts a background goroutine that removes idle clients; call Stop to end it.
func NewRateLimiter(every time.Duration, burst int) *RateLimiter {
	rl := &RateLimiter{
		every:   every,
		burst:   burst,
		clients: make(map[string]*clientLimiter),
		stop:    make(chan struct{}),
	}
	go rl.cleanup()
	return rl
}

// Stop ends the cleanup goroutine started by NewRateLimiter. Safe to call
// more than once.
func (rl *RateLimiter) Stop() {
	rl.stopOnce.Do(func() { close(rl.stop) })
}

// cleanup runs in the background (started by NewRateLimiter): every
// sweepInterval it removes clients that haven't been seen for idleTTL, so the
// map doesn't grow forever. It returns once Stop is called.
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-rl.stop: // the stop channle is closed, so exist
			return
		case now := <-ticker.C: // OR a sweepInterval has passed, so clena up
			rl.removeIdle(now)
		}
	}
}

// removeIdle deletes clients not seen for idleTTL as of now.
func (rl *RateLimiter) removeIdle(now time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for key, c := range rl.clients {
		if now.Sub(c.lastSeen) > idleTTL {
			delete(rl.clients, key)
		}
	}
}

// allow reports whether the client identified by key may make a request now.
func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	c, ok := rl.clients[key]

	// if new client, create a limiter for new client
	if !ok {
		c = &clientLimiter{limiter: rate.NewLimiter(rate.Every(rl.every), rl.burst)}
		rl.clients[key] = c
	}
	c.lastSeen = now
	return c.limiter.Allow()
}

// RateLimit returns middleware that rejects requests over the limit with 429, limiting each
// authenticated user separately. It must run after RequireAuth, since
// limits are keyed by the authenticated user id.
func (rl *RateLimiter) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserID(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
			return
		}
		rl.limit(w, r, next, "user:"+userID)
	})
}

// RateLimitByIP returns middleware that rejects requests over the limit with
// 429, limiting each client IP address separately. For routes that don't
// require login, so there is no user id to limit by.
//
// ipHeader is the header holding the real client IP, set by the reverse
// proxy in front of the server (e.g. "X-Forwarded-For"), or "" if there is
// none (see ClientIP).
func (rl *RateLimiter) RateLimitByIP(ipHeader string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rl.limit(w, r, next, "ip:"+ClientIP(r, ipHeader))
		})
	}
}

// limit runs next if the client identified by key has a token left, and
// otherwise responds 429 with a Retry-After of one refill interval.
// Keys are prefixed ("user:", "ip:") so the same limiter can never mix up a
// user id with an IP address.
func (rl *RateLimiter) limit(w http.ResponseWriter, r *http.Request, next http.Handler, key string) {
	if !rl.allow(key) {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(rl.every)))
		httpx.WriteError(w, http.StatusTooManyRequests, "too many requests, slow down")
		return
	}
	next.ServeHTTP(w, r)
}

// retryAfterSeconds is how long a client over the limit should wait for its
// next token: one refill interval, in whole seconds (Retry-After only takes
// whole seconds), rounded up, and at least 1.
func retryAfterSeconds(every time.Duration) int {
	return max(1, int(math.Ceil(every.Seconds())))
}

// ClientIP returns the IP address of the client that sent r.
//
// If ipHeader is "", it uses r.RemoteAddr: the address of whoever opened the
// connection. Behind a reverse proxy (most hosting platforms), that's the
// proxy, so every client would look the same.
//
// If ipHeader is set, the proxy is trusted to put the client IP in that
// header, and the last address in it is used: proxies append the address
// they received the request from, so the last one was added by the trusted
// proxy, while earlier ones may have been sent (and faked) by the client.
// Only set ipHeader when the server is always behind such a proxy: otherwise
// clients can send the header themselves and pick any IP.
//
// Falls back to r.RemoteAddr if the header is missing or not a valid IP.
func ClientIP(r *http.Request, ipHeader string) string {
	if ipHeader != "" {
		values := strings.Split(r.Header.Get(ipHeader), ",")
		last := strings.TrimSpace(values[len(values)-1])
		if ip := net.ParseIP(last); ip != nil {
			return ip.String()
		}
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
