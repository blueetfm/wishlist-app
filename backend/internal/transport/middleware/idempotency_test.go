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

// fakeStore is an in-memory idempotencyStore that records what the
// middleware asked of it.
type fakeStore struct {
	existing *idempotency.Record // when set, Reserve returns it as already used
	canTake  bool                // whether TakeOver succeeds

	tookOver  bool
	completed *int   // status passed to Complete
	body      string // body passed to Complete
	released  bool
	// ctxErr is the error of the context Complete/Release got, to check
	// they still run after the client disconnected.
	ctxErr error
}

func (f *fakeStore) Reserve(_ context.Context, userID, key, method, path, hash string) (*idempotency.Record, bool, error) {
	if f.existing != nil {
		return f.existing, false, nil
	}
	now := time.Now()
	return &idempotency.Record{ID: "idem-1", LockedAt: &now, Method: method, Path: path, RequestHash: hash}, true, nil
}

func (f *fakeStore) TakeOver(_ context.Context, rec *idempotency.Record) (*idempotency.Record, bool, error) {
	if !f.canTake {
		return nil, false, nil
	}
	f.tookOver = true
	now := time.Now()
	taken := *rec
	taken.LockedAt = &now
	return &taken, true, nil
}

func (f *fakeStore) Complete(ctx context.Context, _ *idempotency.Record, status int, body []byte) error {
	f.completed, f.body, f.ctxErr = &status, string(body), ctx.Err()
	return nil
}

func (f *fakeStore) Release(ctx context.Context, _ *idempotency.Record) error {
	f.released, f.ctxErr = true, ctx.Err()
	return nil
}

const testPath = "/api/v1/wishlists"

func hashOf(body string) string {
	h := sha256.Sum256([]byte(body))
	return hex.EncodeToString(h[:])
}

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

func serve(store *fakeStore, h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	RequireIdempotencyKey(store)(h).ServeHTTP(rec, r)
	return rec
}

// Test that a new key runs the handler and saves its response
func Test_Idempotency_New_Completes(t *testing.T) {
	t.Parallel()

	store := &fakeStore{}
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

	ctx, disconnect := context.WithCancel(context.Background())
	var handlerCtxErr error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		disconnect() // the client hangs up while the handler is working
		handlerCtxErr = r.Context().Err()
		w.WriteHeader(201)
	})

	store := &fakeStore{}
	serve(store, handler, idempotentRequest(ctx, `{}`))

	assert.NoError(t, handlerCtxErr, "the handler's context must not be cancelled by the client")
	require.NotNil(t, store.completed)
	assert.NoError(t, store.ctxErr, "Complete must get a live context")
}

// Test that a 5xx frees the key instead of saving it
func Test_Idempotency_ServerError_Releases(t *testing.T) {
	t.Parallel()

	store := &fakeStore{}
	serve(store, writeStatus(500, `{"error":"boom"}`), idempotentRequest(context.Background(), `{}`))

	assert.True(t, store.released)
	assert.Nil(t, store.completed)
}

// Test that a panicking handler frees the key, and the panic carries on
func Test_Idempotency_Panic_Releases(t *testing.T) {
	t.Parallel()

	store := &fakeStore{}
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
	store := &fakeStore{existing: existingRow(nil, &status, `{}`)}

	rec := serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{"title":"other"}`))
	assert.Equal(t, 422, rec.Code)

	other := existingRow(nil, &status, `{}`)
	other.Path = "/api/v1/comments"
	store = &fakeStore{existing: other}
	rec = serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{}`))
	assert.Equal(t, 422, rec.Code)
}

// Test 4: an unlocked key replays the stored response without running the handler
func Test_Idempotency_Finished_Replays(t *testing.T) {
	t.Parallel()

	status := 201
	store := &fakeStore{existing: existingRow(nil, &status, `{"id":"wl-1"}`)}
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
	store := &fakeStore{existing: existingRow(&now, nil, ""), canTake: false}

	rec := serve(store, writeStatus(201, `{}`), idempotentRequest(context.Background(), `{}`))

	assert.Equal(t, 409, rec.Code)
	assert.Equal(t, "1", rec.Header().Get("Retry-After"))
	assert.Nil(t, store.completed)
}

// Test scenario b: a stale lock is taken over and the handler runs again
func Test_Idempotency_StaleLock_TakesOver(t *testing.T) {
	t.Parallel()

	old := time.Now().Add(-time.Hour)
	store := &fakeStore{existing: existingRow(&old, nil, ""), canTake: true}

	rec := serve(store, writeStatus(201, `{"id":"wl-1"}`), idempotentRequest(context.Background(), `{}`))

	assert.True(t, store.tookOver)
	assert.Equal(t, 201, rec.Code)
	require.NotNil(t, store.completed)
	assert.Equal(t, 201, *store.completed)
}
