package idempotency

import (
	"context"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var idempotencyRowColumns = []string{
	"id", "user_id", "idempotency_key", "created_at", "locked_at",
	"method", "path", "request_hash", "response_status", "response_body",
}

func newMockPool(t *testing.T) pgxmock.PgxPoolIface {
	// 1. mark this function as test helper
	// when a test fails, the file name and line number of the calling test func
	// will be called
	t.Helper()

	// 2. initialize mock db pool
	mock, err := pgxmock.NewPool()

	// 3. test executions will stop immediately when errors occur
	require.NoError(t, err)

	// 4. each test will schedule its own cleanup, instead of having to call
	// `defer mock.Close()` in each test
	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	return mock
}

// Test reserving a brand new idempotency key
func Test_Reserve_New(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	mock.ExpectQuery(`INSERT INTO idempotency_keys`).
		WithArgs("user-1", "ikey-1", "POST", "/wishlists", "hash-1").
		WillReturnRows(pgxmock.NewRows(idempotencyRowColumns).
			AddRow("idem-1", "user-1", "ikey-1", now, &now, "POST", "/wishlists", "hash-1", nil, nil))

	got, reserved, err := svc.Reserve(context.Background(), "user-1", "ikey-1", "POST", "/wishlists", "hash-1")

	require.NoError(t, err)
	assert.True(t, reserved)
	assert.Equal(t, "idem-1", got.ID)
	require.NotNil(t, got.LockedAt, "a new key starts locked")
}

// Test that reserving an already-used key returns the existing record
// instead of creating a new one (the INSERT ... ON CONFLICT DO NOTHING
// returns no rows, so Reserve falls back to calling `service.get`, which is just a SELECT)
func Test_Reserve_Conflict(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	status := 201
	body := []byte(`{"id":"wl-1"}`)

	// this insert should not return any rows in the expected result set
	mock.ExpectQuery(`INSERT INTO idempotency_keys`).
		WithArgs("user-1", "ikey-1", "POST", "/wishlists", "hash-1").
		WillReturnRows(pgxmock.NewRows(idempotencyRowColumns))

	// a finished request: unlocked, with a stored response
	mock.ExpectQuery(`SELECT (.+) FROM idempotency_keys`).
		WithArgs("user-1", "ikey-1").
		WillReturnRows(pgxmock.NewRows(idempotencyRowColumns).
			AddRow("idem-1", "user-1", "ikey-1", now, nil, "POST", "/wishlists", "hash-1", &status, body))

	got, reserved, err := svc.Reserve(context.Background(), "user-1", "ikey-1", "POST", "/wishlists", "hash-1")

	require.NoError(t, err)
	assert.False(t, reserved)
	assert.Equal(t, "idem-1", got.ID)
	assert.Nil(t, got.LockedAt)
	require.NotNil(t, got.ResponseStatus)
	assert.Equal(t, status, *got.ResponseStatus)
	assert.Equal(t, body, got.ResponseBody)
}

// lockedRecord is a key locked at a fixed time, as Reserve would return it.
func lockedRecord() *Record {
	lockedAt := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	return &Record{ID: "idem-1", LockedAt: &lockedAt}
}

// Test taking over a stale lock: the row comes back re-locked
func Test_TakeOver_Stale(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)
	rec := lockedRecord()

	now := time.Now()
	mock.ExpectQuery(`UPDATE idempotency_keys`).
		WithArgs("idem-1", *rec.LockedAt, LockTimeout.Seconds()).
		WillReturnRows(pgxmock.NewRows(idempotencyRowColumns).
			AddRow("idem-1", "user-1", "ikey-1", now, &now, "POST", "/wishlists", "hash-1", nil, nil))

	got, took, err := svc.TakeOver(context.Background(), rec)

	require.NoError(t, err)
	assert.True(t, took)
	require.NotNil(t, got.LockedAt)
	assert.Equal(t, now, *got.LockedAt, "the new lock time is the new fencing token")
}

// Test that a recent lock (or one someone else re-locked first) is not taken over:
// the UPDATE's WHERE matches nothing, so no row comes back
func Test_TakeOver_NotStale(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)
	rec := lockedRecord()

	mock.ExpectQuery(`UPDATE idempotency_keys`).
		WithArgs("idem-1", *rec.LockedAt, LockTimeout.Seconds()).
		WillReturnRows(pgxmock.NewRows(idempotencyRowColumns))

	got, took, err := svc.TakeOver(context.Background(), rec)

	require.NoError(t, err)
	assert.False(t, took)
	assert.Nil(t, got)
}

// Test completing a previously reserved request: saves the response and unlocks
func Test_Complete(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)
	rec := lockedRecord()

	body := []byte(`{"ok":true}`)
	mock.ExpectExec(`UPDATE idempotency_keys\s+SET response_status = \$1, response_body = \$2, locked_at = NULL`).
		WithArgs(200, body, "idem-1", *rec.LockedAt).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := svc.Complete(context.Background(), rec, 200, body)

	require.NoError(t, err)
}

// Test that Complete writes nothing if another request took the key over
// (locked_at no longer matches)
func Test_Complete_LockLost(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)
	rec := lockedRecord()

	body := []byte(`{"ok":true}`)
	mock.ExpectExec(`UPDATE idempotency_keys`).
		WithArgs(200, body, "idem-1", *rec.LockedAt).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err := svc.Complete(context.Background(), rec, 200, body)

	assert.ErrorIs(t, err, ErrReservationLost)
}

// Test releasing a key so a retry runs the handler again
func Test_Release(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)
	rec := lockedRecord()

	mock.ExpectExec(`DELETE FROM idempotency_keys`).
		WithArgs("idem-1", *rec.LockedAt).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	require.NoError(t, svc.Release(context.Background(), rec))
}
