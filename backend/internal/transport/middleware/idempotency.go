package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/blueetfm/wishlist-app/backend/internal/idempotency"
)

const (
	// handlerTimeout bounds a request's handler once it no longer stops when
	// the client disconnects. Must stay well below idempotency.LockTimeout,
	// so a key can't be taken over while its handler may still be running.
	handlerTimeout = 30 * time.Second

	// finishTimeout bounds saving the result (Complete or Release).
	finishTimeout = 5 * time.Second
)

// idempotencyStore is the part of idempotency.Service this middleware uses.
// An interface, so tests can substitute a stub (stubStore).
type idempotencyStore interface {
	Reserve(ctx context.Context, userID, key, method, path, requestHash string) (*idempotency.Record, bool, error)
	TakeOver(ctx context.Context, rec *idempotency.Record) (*idempotency.Record, bool, error)
	Complete(ctx context.Context, rec *idempotency.Record, status int, body []byte) error
	Release(ctx context.Context, rec *idempotency.Record) error
}

// RequireIdempotencyKey returns middleware that, when a client sends an
// "Idempotency-Key" header, ensures the request is only executed once per
// (user, key): a retry with the same key and body replays the
// original response instead of re-running the handler.
// Requests without the header are passed through unchanged.
func RequireIdempotencyKey(svc idempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Obtains the key
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			userID, ok := UserID(r.Context())
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				// Over the LimitBody cap: say so, rather than a vague 400
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) {
					writeIdempotencyError(w, http.StatusRequestEntityTooLarge, "request body too large")
					return
				}
				writeIdempotencyError(w, http.StatusBadRequest, "failed to read request body")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			hash := sha256.Sum256(body)
			requestHash := hex.EncodeToString(hash[:])

			// 2. Attempts to claim (userID, key) for a new request.
			// Returns true if this call created the row (the caller should execute the handler and call Complete).
			// Returns false and the existing record if the key was already used.
			record, reserved, err := svc.Reserve(r.Context(), userID, key, r.Method, r.URL.Path, requestHash)
			if err != nil {
				writeIdempotencyError(w, http.StatusInternalServerError, "failed to process idempotency key")
				return
			}

			// 3. If key already exists, consider few scenarios...
			if !reserved {
				// SCENARIO A: The key was used for a different request (another
				// endpoint, or another body).
				if record.Method != r.Method || record.Path != r.URL.Path || record.RequestHash != requestHash {
					writeIdempotencyError(w, http.StatusUnprocessableEntity, "Idempotency-Key was already used with a different request")
					return
				}

				// SCENARIO B: Not locked
				// Original request finished.
				// Replay its stored response, so the retry gets exactly what the first attempt did
				if record.LockedAt == nil {
					if record.ResponseStatus == nil {
						writeIdempotencyError(w, http.StatusInternalServerError, "failed to process idempotency key")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Idempotent-Replayed", "true")
					w.WriteHeader(*record.ResponseStatus)
					w.Write(record.ResponseBody)
					return
				}

				// SCENARIO C: Locked
				// Original req is still running, or its server crashed.
				// TakeOver re-locks the key only if the lock is stale
				taken, took, err := svc.TakeOver(r.Context(), record)
				if err != nil {
					writeIdempotencyError(w, http.StatusInternalServerError, "failed to process idempotency key")
					return
				}

				// SCENARIO C1: locked_at is recent (request still in flight)
				if !took {
					w.Header().Set("Retry-After", "1")
					writeIdempotencyError(w, http.StatusConflict, "a request with this Idempotency-Key is already being processed")
					return
				}

				// SCENARIO C2: locked_at was old (server crashed).
				// Return the idempotency record that TakeOver returned
				record = taken
			}

			runLocked(svc, record, next, w, r)
		})
	}
}

// runLocked runs the handler for a request that holds the key's lock, then
// saves the result through saveResult
func runLocked(svc idempotencyStore, record *idempotency.Record, next http.Handler, w http.ResponseWriter, r *http.Request) {
	// 1. Detach from the client's connection, so the handler keeps going even
	// if the client hangs up, and its result is saved for the client's retry.
	ctx, cancel := detached(r, handlerTimeout)
	defer cancel()

	// 2. Wrap w in a recorder: everything the handler sends the client is
	// also copied, so it can be saved for replay.
	rec := &idempotencyResponseRecorder{ResponseWriter: w, status: http.StatusOK}

	// 3. Schedule saving the result. A deferred call runs when runLocked
	// returns, whether the handler returned normally or panicked.
	// panicked starts true and is only set to false once the handler has
	// returned, so if it's still true when saveResult runs, the handler
	// panicked. The panic then carries on to net/http, which logs it.
	panicked := true
	defer func() { saveResult(svc, record, rec, panicked, r) }()

	// 4. Run the handler, with the recorder and the detached context.
	next.ServeHTTP(rec, r.WithContext(ctx))
	panicked = false
}

// saveResult saves the handler's response for replay (Complete), or frees the key so a retry runs the handler again (Release).
func saveResult(svc idempotencyStore, record *idempotency.Record, rec *idempotencyResponseRecorder, panicked bool, r *http.Request) {
	// 1. Detach with a withoutCancel context
	// Cancel after timeout of `finishTimeout` seconds
	ctx, cancel := detached(r, finishTimeout)
	defer cancel()

	// 2. Save or free the key
	var err error
	if panicked || rec.status >= http.StatusInternalServerError {
		// SCENARIO A: the handler panicked or failed with a 5xx.
		// Free the key, so a retry runs the handler again.
		err = svc.Release(ctx, record)
	} else {
		// SCENARIO B: 2xx or 4xx. The same request would get the same result,
		// so save it: retries replay it, and the key is unlocked.
		err = svc.Complete(ctx, record, rec.status, rec.body.Bytes())
	}

	if err != nil {
		log.Printf("idempotency: save result for key %s (status %d, panicked %t): %v", record.ID, rec.status, panicked, err)
	}
}

// detached returns a new context that keeps the existing request
// but is not cancelled when the client disconnects.
// It will only be cancelled after timeout.
// https://dev.to/gabrielanhaia/contextwithoutcancel-when-you-need-work-that-outlives-its-caller-453g
func detached(r *http.Request, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(r.Context()), timeout)
}

// idempotencyResponseRecorder captures the response written by the wrapped
// handler so it can be persisted for future replay, while still forwarding
// it to the real client.
type idempotencyResponseRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func (r *idempotencyResponseRecorder) WriteHeader(status int) {
	// Like net/http, only the first status counts.
	if r.wroteHeader {
		return
	}
	r.wroteHeader = true
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *idempotencyResponseRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	// Keep the bytes even if the client has gone: the saved copy is what
	// its retry will get.
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

func writeIdempotencyError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
