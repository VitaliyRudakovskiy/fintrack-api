package idempotency

import "time"

type CreateKey struct {
	ProfileID   int64
	Operation   string
	Key         string
	RequestHash string
	ExpiresAt   time.Time
}
