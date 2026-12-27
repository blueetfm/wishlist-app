package middleware

import "net/http"

const MaxRequestBodyBytes = 64 << 10 // 64kB

// LimitBody returns middleware (a function that takes a http.Handler - the next handler/route in the chain as input
// and also returns a http.Handler - the wrapped handler that performs the body size check before executing the next handler)
// This caps request bodies at maxBodyBytes.
// Reading past the limit returns an erorr, which http handlers turn into 413
func LimitBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

			next.ServeHTTP(w, r)
		})
	}
}