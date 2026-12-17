package idempotency

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/blueetfm/wishlist-app/backend/internal/db"
)

const (
	// LockTimeout is how long a locked key (a request still running) blocks
	// retries.
	// Any longer interval is assumed to mean the server crashed
	// and a retry may take the key over.
	// It must be longer than a handler can run, or a slow request could be run twice.
	LockTimeout = 2 * time.Minute
)

// Keys older than 24 hours are deleted by a pg_cron job in Supabase, not by
// this service: see supabase/cron.sql at the repo root.

// ErrReservationLost is returned by Complete and Release when the caller no
// longer holds the key's lock: another request took it over, or the row was
// deleted.
var ErrReservationLost = errors.New("idempotency key lock no longer held")

// Service persists Idempotency-Key reservations so retried requests can
// replay the original response instead of re-running the handler.
//
// Concurrency control is a mix of both kinds:
//   - Pessimistic for running the request: Reserve (and TakeOver) lock the
//     key by setting locked_at, and other requests with the key are turned
//     away (409) while it is held, instead of running and checking for a
//     clash afterwards. The lock is a lease: it expires after LockTimeout,
//     so a crashed server can't hold it forever.
//   - Optimistic for changing the lock: TakeOver, Complete and Release read
//     the row without locking it, then write only if locked_at still has
//     the value they read (compare-and-swap). If it changed, the write
//     matches no row and they back off.
type Service struct {
	pool db.Pool
}

// NewService constructs a Service backed by the given pool.
func NewService(pool db.Pool) *Service {
	return &Service{pool: pool}
}

const idempotencyColumns = `id, user_id, idempotency_key, created_at, locked_at, method, path, request_hash, response_status, response_body`

func scanRecord(row pgx.Row) (Record, error) {
	var rec Record
	err := row.Scan(&rec.ID, &rec.UserID, &rec.IdempotencyKey, &rec.CreatedAt, &rec.LockedAt,
		&rec.Method, &rec.Path, &rec.RequestHash, &rec.ResponseStatus, &rec.ResponseBody)
	return rec, err
}

// Reserve attempts to claim (userID, key) for a new request, by inserting a
// locked row for it.
//
// Returns (record, reserved, err):
//   - record: the row for (userID, key). Either the one this call just
//     inserted, or the one that already existed.
//   - reserved: true if this call inserted the row, so it now holds the
//     key's lock: the caller should run the handler, then call Complete or
//     Release. false if the key was already used: record is the existing
//     row, in whatever state it is (locked or finished), and the caller
//     checks its method/path/hash and LockedAt to decide what to do.
//   - err: a database error. record and reserved are then meaningless.
func (s *Service) Reserve(ctx context.Context, userID, key, method, path, requestHash string) (*Record, bool, error) {
	// no rows returned if the tuple key already exists
	row := s.pool.QueryRow(ctx, `
		INSERT INTO idempotency_keys (user_id, idempotency_key, method, path, request_hash)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, idempotency_key) DO NOTHING
		RETURNING `+idempotencyColumns, userID, key, method, path, requestHash)

	rec, err := scanRecord(row)

	// essentially, if there was a previous conflict, get the already existing one
	if errors.Is(err, pgx.ErrNoRows) {
		existing, getErr := s.get(ctx, userID, key)
		if getErr != nil {
			return nil, false, getErr
		}
		return existing, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	// else return the newly created one
	return &rec, true, nil
}

// get returns the existing row for (userID, key), or pgx.ErrNoRows if
// there is none.
func (s *Service) get(ctx context.Context, userID, key string) (*Record, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+idempotencyColumns+`
		FROM idempotency_keys
		WHERE user_id = $1 AND idempotency_key = $2
	`, userID, key)

	rec, err := scanRecord(row)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// TakeOver is used to relock a key so a retry can run the request again.
// This is useful IF a key was locked but the server crashed, resulting in a
// stale lock (older than LockTimeout). rec is the row as the caller read it.
//
// Returns (taken, took, err):
//   - taken: the row after re-locking, with its new locked_at. The caller
//     must pass this (not rec) to Complete or Release, since locked_at is
//     how they check the caller still holds the lock. nil when took is false.
//   - took: true if this call now holds the lock (the lock was stale and
//     nobody else took it first): the caller should run the handler.
//     false if the lock is still recent (the original request is probably
//     still running), or another retry took it over first, or the request
//     finished in the meantime: the caller should not run the handler.
//   - err: a database error.
//
// If several retries try at once, only one gets the row back (took = true);
// the others get took = false. It checks this by comparing the `locked_at`
// value in the table with the value in rec.
// The stale check uses Postgres's clock (now()) to prevent any clock drift from Go server.
func (s *Service) TakeOver(ctx context.Context, rec *Record) (*Record, bool, error) {
	if rec.LockedAt == nil {
		return nil, false, nil
	}

	// check whether this lock is stale
	row := s.pool.QueryRow(ctx, `
		UPDATE idempotency_keys
		SET locked_at = now()
		WHERE id = $1
		  AND locked_at = $2
		  AND locked_at < now() - make_interval(secs => $3) 
		RETURNING `+idempotencyColumns, rec.ID, *rec.LockedAt, LockTimeout.Seconds())

	taken, err := scanRecord(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &taken, true, nil
}

// Complete records the response and unlocks it (locked_at = NULL), so later retries replay the response.
// rec must be the record the caller locked: from Reserve, or from TakeOver.
//
// Returns err:
//   - nil: the response was saved.
//   - ErrReservationLost: nothing was saved, because the caller no longer
//     holds the lock (another request took the key over, or the row is gone).
//   - any other error: a database error; nothing was saved.
//
// (optimistic concurrency control, like TakeOver)the row is only updated if its
// locked_at still equals the value from when the caller locked it.
func (s *Service) Complete(ctx context.Context, rec *Record, status int, body []byte) error {
	if rec.LockedAt == nil {
		return ErrReservationLost
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE idempotency_keys
		SET response_status = $1, response_body = $2, locked_at = NULL
		WHERE id = $3 AND locked_at = $4
	`, status, body, rec.ID, *rec.LockedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReservationLost
	}
	return nil
}

// Release deletes a key and is used when the handler/server failed with a 5xx
// (or panicked), so a retry with the same key runs the handler again.
// rec must be the record the caller locked: from Reserve, or from TakeOver.
//
// Returns err:
//   - nil: the key was deleted.
//   - ErrReservationLost: nothing was deleted, because the caller no longer
//     holds the lock (same fencing check as Complete).
//   - any other error: a database error; nothing was deleted.
func (s *Service) Release(ctx context.Context, rec *Record) error {
	if rec.LockedAt == nil {
		return ErrReservationLost
	}
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM idempotency_keys
		WHERE id = $1 AND locked_at = $2
	`, rec.ID, *rec.LockedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReservationLost
	}
	return nil
}
