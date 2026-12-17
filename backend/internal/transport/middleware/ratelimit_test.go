package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func requestAs(userID string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	return r.WithContext(context.WithValue(r.Context(), userIDContextKey, userID))
}

// Test that each user gets their own burst, and requests over it get 429
func Test_RateLimiter(t *testing.T) {
	t.Parallel()

	rl := NewRateLimiter(time.Hour, 2)
	t.Cleanup(rl.Stop) // end the cleanup goroutine when the test finishes
	h := rl.RateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	codes := func(userID string, n int) []int {
		var out []int
		for range n {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, requestAs(userID))
			out = append(out, rec.Code)
		}
		return out
	}

	assert.Equal(t, []int{204, 204, 429}, codes("u-1", 3))
	assert.Equal(t, []int{204}, codes("u-2", 1), "other users are not affected")
}

// Test that removeIdle deletes only clients not seen for idleTTL
func Test_RateLimiter_RemoveIdle(t *testing.T) {
	t.Parallel()

	rl := NewRateLimiter(time.Hour, 2)
	t.Cleanup(rl.Stop)

	now := time.Now()
	rl.clients["idle"] = &clientLimiter{lastSeen: now.Add(-idleTTL - time.Second)}
	rl.clients["active"] = &clientLimiter{lastSeen: now.Add(-time.Minute)}

	rl.removeIdle(now)

	assert.NotContains(t, rl.clients, "idle")
	assert.Contains(t, rl.clients, "active")
}

// Test that Stop can be called more than once without panicking
func Test_RateLimiter_StopTwice(t *testing.T) {
	t.Parallel()

	rl := NewRateLimiter(time.Hour, 2)
	assert.NotPanics(t, func() {
		rl.Stop()
		rl.Stop()
	})
}

// Test that the Retry-After header matches the limiter's refill interval
func Test_RateLimiter_RetryAfter(t *testing.T) {
	t.Parallel()

	rl := NewRateLimiter(30*time.Second, 1)
	t.Cleanup(rl.Stop)
	h := rl.RateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h.ServeHTTP(httptest.NewRecorder(), requestAs("u-1")) // uses the only token
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, requestAs("u-1"))

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "30", rec.Header().Get("Retry-After"))
}

// Test rounding of Retry-After: whole seconds, rounded up, at least 1
func Test_retryAfterSeconds(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 10, retryAfterSeconds(10*time.Second))
	assert.Equal(t, 3, retryAfterSeconds(2500*time.Millisecond))
	assert.Equal(t, 1, retryAfterSeconds(500*time.Millisecond))
}

// requestFrom builds a request that arrived from remoteAddr, with optional headers.
func requestFrom(remoteAddr string, header ...string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remoteAddr
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	return r
}

// Test that RateLimitByIP gives each IP its own limit, and needs no login
func Test_RateLimitByIP(t *testing.T) {
	t.Parallel()

	rl := NewRateLimiter(time.Hour, 2)
	t.Cleanup(rl.Stop)
	h := rl.RateLimitByIP("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	codes := func(remoteAddr string, n int) []int {
		var out []int
		for range n {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, requestFrom(remoteAddr))
			out = append(out, rec.Code)
		}
		return out
	}

	assert.Equal(t, []int{204, 204, 429}, codes("1.2.3.4:5000", 3))
	assert.Equal(t, []int{429}, codes("1.2.3.4:6000", 1), "a different port is the same client")
	assert.Equal(t, []int{204}, codes("5.6.7.8:5000", 1), "other IPs are not affected")
}

// Test how ClientIP picks the client's IP address
func Test_ClientIP(t *testing.T) {
	t.Parallel()

	// no trusted header: the connection's address, without the port
	assert.Equal(t, "1.2.3.4", ClientIP(requestFrom("1.2.3.4:5000"), ""))

	// no trusted header: a header sent by the client is ignored
	assert.Equal(t, "1.2.3.4", ClientIP(requestFrom("1.2.3.4:5000", "X-Forwarded-For", "9.9.9.9"), ""))

	// trusted header: the last address, the one added by the proxy
	assert.Equal(t, "5.6.7.8", ClientIP(requestFrom("10.0.0.1:5000", "X-Forwarded-For", "9.9.9.9, 5.6.7.8"), "X-Forwarded-For"))

	// trusted header missing or invalid: fall back to the connection's address
	assert.Equal(t, "10.0.0.1", ClientIP(requestFrom("10.0.0.1:5000"), "X-Forwarded-For"))
	assert.Equal(t, "10.0.0.1", ClientIP(requestFrom("10.0.0.1:5000", "X-Forwarded-For", "not-an-ip"), "X-Forwarded-For"))
}
