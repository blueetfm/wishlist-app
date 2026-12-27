package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/blueetfm/wishlist-app/backend/internal/idempotency"
)

// stubStore is a stub (with spy fields) of idempotencyStore: it returns the
// answers each test sets up, and records what the
// middleware asked of it.
type stubStore struct {
	existing *idempotency.Record // when set, Reserve returns it as already used
	canTake  bool                // whether TakeOver succeeds

	reserved  bool
	tookOver  bool
	completed *int   // status passed to Complete
	body      string // body passed to Complete
	released  bool
	// ctxErr is the error of the context Complete/Release got, to check
	// they still run after the client disconnected.
	ctxErr error
}

// Fake functions for stubStore
func (f *stubStore) Reserve(_ context.Context, userID, key, method, path, hash string) (*idempotency.Record, bool, error) {
	f.reserved = true
	if f.existing != nil {
		return f.existing, false, nil
	}
	now := time.Now()
	return &idempotency.Record{ID: "idem-1", LockedAt: &now, Method: method, Path: path, RequestHash: hash}, true, nil
}

func (f *stubStore) TakeOver(_ context.Context, rec *idempotency.Record) (*idempotency.Record, bool, error) {
	if !f.canTake {
		return nil, false, nil
	}
	f.tookOver = true
	now := time.Now()
	taken := *rec
	taken.LockedAt = &now
	return &taken, true, nil
}

func (f *stubStore) Complete(ctx context.Context, _ *idempotency.Record, status int, body []byte) error {
	f.completed, f.body, f.ctxErr = &status, string(body), ctx.Err()
	return nil
}

func (f *stubStore) Release(ctx context.Context, _ *idempotency.Record) error {
	f.released, f.ctxErr = true, ctx.Err()
	return nil
}

const testPath = "/api/v1/wishlists"

func hashOf(body string) string {
	h := sha256.Sum256([]byte(body))
	return hex.EncodeToString(h[:])
}

// idempotentRequest builds a fake POST request, as if it had already passed
// through `auth`: it carries an Idempotency-Key header, and the user id in its
// context.
// ctx stands in for the client's connection: cancelling it simulates client disconnecting
func idempotentRequest(ctx context.Context, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, testPath, strings.NewReader(body))
	r.Header.Set("Idempotency-Key", "ikey-1")
	return r.WithContext(context.WithValue(ctx, userIDContextKey, "user-1"))
}

// existingRow is a row already stored for the same request as idempotentRequest(..., "{}").
func existingRow(lockedAt *time.Time, status *int, body string) *idempotency.Record {
	return &idempotency.Record{
		ID: "idem-1", Method: http.MethodPost, Path: testPath, RequestHash: hashOf("{}"),
		LockedAt: lockedAt, ResponseStatus: status, ResponseBody: []byte(body),
	}
}

func writeStatus(status int, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	})
}

// serve wraps handler h in the idempotency middleware (using the stub store),
// sends it request r, and returns the recorded response for the test to check.
func serve(store *stubStore, h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	RequireIdempotencyKey(store)(h).ServeHTTP(rec, r)
	return rec
}

/* TESTS */
// Test that a new key runs the handler and saves its response
func Test_Idempotency_New_Completes(t *testing.T) {
	t.Parallel()

	store := &stubStore{}
	rec := serve(store, writeStatus(201, `{"id":"wl-1"}`), idempotentRequest(context.Background(), `{}`))

	assert.Equal(t, 201, rec.Code)
	require.NotNil(t, store.completed)
	assert.Equal(t, 201, *store.completed)
	assert.Equal(t, `{"id":"wl-1"}`, store.body)
}

// Test that when the client disconnects mid-request, the handler still runs
// with a live context and its result is still saved
func Test_Idempotency_ClientDisconnects(t *testing.T) {
	t.Parallel()

	// 1. A fake client connection: calling disconnect() cancels ctx, like
	// net/http does when a real client hangs up.
	ctx, disconnect := context.WithCancel(context.Background())

	// 2. A fake handler that disconnects the client halfway through, then
	// records whether its own context got cancelled by that.
	var handlerCtxErr error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		disconnect()
		handlerCtxErr = r.Context().Err()
		w.WriteHeader(201)
	})

	// 3. Send a request with a new key through the middleware.
	store := &stubStore{}
	serve(store, handler, idempotentRequest(ctx, `{}`))

	// 4. Asseret that handler keeps running after the client disconnects and its detached context was not cancelled.
	assert.NoError(t, handlerCtxErr, "the handler's context must not be cancelled by the client")

	// 5. Saving the result still works after the client disconnects:
	// Complete was called, with a context that was not cancelled.
	require.NotNil(t, store.completed, "Complete must be called")
	assert.NoError(t, store.ctxErr, "Complete must get a context that isn't cancelled")
}

// Test that a 5xx frees the key instead of saving it
func Test_Idempotency_ServerError_Releases(t *testing.T) {
	t.Parallel()

	store := &stubStore{}
	serve(store, writeStatus(500, `{"error":"boom"}`), idempotentRequest(context.Background(), `{}`))

	assert.True(t, store.released)
	assert.Nil(t, store.completed)
}

// Test that a panicking handler frees the key, and the panic carries on
func Test_Idempotency_Panic_Releases(t *testing.T) {
	t.Parallel()

	store := &stubStore{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") })

	assert.PanicsWithValue(t, "boom", func() {
		serve(store, handler, idempotentRequest(context.Background(), `{}`))
	})
	assert.True(t, store.released)
}

// Test 3.0: same key, different body or endpoint → 422, whatever the row's state
func Test_Idempotency_DifferentRequest(t *testing.T) {
	t.Parallel()

	status := 201
	store := &stubStore{existing: existingRow(nil, &status, `{}`)}

	rec := serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{"title":"other"}`))
	assert.Equal(t, 422, rec.Code)

	other := existingRow(nil, &status, `{}`)
	other.Path = "/api/v1/comments"
	store = &stubStore{existing: other}
	rec = serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{}`))
	assert.Equal(t, 422, rec.Code)
}

// Test 4: an unlocked key replays the stored response without running the handler
func Test_Idempotency_Finished_Replays(t *testing.T) {
	t.Parallel()

	status := 201
	store := &stubStore{existing: existingRow(nil, &status, `{"id":"wl-1"}`)}
	ran := false
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ran = true })

	rec := serve(store, handler, idempotentRequest(context.Background(), `{}`))

	assert.False(t, ran)
	assert.Equal(t, 201, rec.Code)
	assert.Equal(t, `{"id":"wl-1"}`, rec.Body.String())
	assert.Equal(t, "true", rec.Header().Get("Idempotent-Replayed"))
}

// Test scenario a: a recent lock (TakeOver refuses) → 409 with Retry-After
func Test_Idempotency_InFlight(t *testing.T) {
	t.Parallel()

	now := time.Now()
	store := &stubStore{existing: existingRow(&now, nil, ""), canTake: false}

	rec := serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{}`))

	assert.Equal(t, 409, rec.Code)
	assert.Equal(t, "1", rec.Header().Get("Retry-After"))
	assert.Nil(t, store.completed)
}

// Test scenario b: a stale lock is taken over and the handler runs again
func Test_Idempotency_StaleLock_TakesOver(t *testing.T) {
	t.Parallel()

	old := time.Now().Add(-time.Hour)
	store := &stubStore{existing: existingRow(&old, nil, ""), canTake: true}

	rec := serve(store, writeStatus(201, `{"id":"wl-1"}`), idempotentRequest(context.Background(), `{}`))

	assert.True(t, store.tookOver)
	assert.Equal(t, 201, rec.Code)
	require.NotNil(t, store.completed)
	assert.Equal(t, 201, *store.completed)
}

// Test that a body over the LimitBody cap is rejected with 413 before a key
// is reserved or the handler runs
func Test_Idempotency_BodyTooLarge(t *testing.T) {
	t.Parallel()

	store := &stubStore{}
	r := idempotentRequest(context.Background(), `{"title":"far too long"}`)
	rec := httptest.NewRecorder()
	r.Body = http.MaxBytesReader(rec, r.Body, 5)

	handlerRan := false
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handlerRan = true })
	RequireIdempotencyKey(store)(h).ServeHTTP(rec, r)

	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	assert.False(t, store.reserved, "no key should be reserved")
	assert.False(t, handlerRan, "handler should not run")
}
