package idempotency

import "time"

// Refernece: https://brandur.org/idempotency-keys
// Record tracks a single (user, Idempotency-Key) request so
// retries can replay the original response instead of re-executing the
// handler.
// LockedAt indicates whether a key is actively being used
// ResponseStatus/ResponseBody are nil until it has finished.
type Record struct {
	ID             string
	UserID         string
	IdempotencyKey string
	CreatedAt      time.Time
	LockedAt       *time.Time
	Method         string
	Path           string
	RequestHash    string
	ResponseStatus *int
	ResponseBody   []byte
}
