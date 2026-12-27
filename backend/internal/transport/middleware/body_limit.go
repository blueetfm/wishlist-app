package middleware

import "net/http"

// MaxRequestBodyBytes is the largest request body the API reads: 64 KiB
// (65,536 bytes). The biggest real body, a 2000-character comment of emoji
// escaped in JSON, is about 24 KB, so this leaves plenty of room.
const MaxRequestBodyBytes = 64 << 10

// LimitBody caps request bodies at maxBytes. Reading past the limit returns a
// *http.MaxBytesError, which handlers turn into 413 (httpx.WriteDecodeError).
// Without it, the idempotency middleware's io.ReadAll would read a body of any
// size into memory.
//
// It returns middleware: a function that takes the next handler in the chain
// and returns a handler wrapping it, which limits the body before calling next.
func LimitBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

			next.ServeHTTP(w, r)
		})
	}
}
