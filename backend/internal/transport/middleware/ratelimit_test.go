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

	h := NewRateLimiter(time.Hour, 2).Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
