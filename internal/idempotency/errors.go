package idempotency

import "errors"

var (
	ErrConflict = errors.New("idempotency key was used with a different request")
	ErrNotFound = errors.New("idempotency key not found")
	ErrNoResult = errors.New("idempotency key has no result")
)
