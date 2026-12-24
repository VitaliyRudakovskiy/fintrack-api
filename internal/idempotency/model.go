package idempotency

import "time"

type CreateKey struct {
	ProfileID   int64
	Operation   string
	Key         string
	RequestHash string
	ExpiresAt   time.Time
}

type StoredKey struct {
	RequestHash string
	ResourceID  *int64
	ExpiresAt   time.Time
}

type SaveResult struct {
	ProfileID      int64
	Operation      string
	Key            string
	ResourceType   string
	ResourceID     int64
	ResponseStatus int
}
