package transaction

import "errors"

var (
	ErrNotFound       = errors.New("transaction not found")
	ErrValidation     = errors.New("transaction validation failed")
	ErrInvalidId      = errors.New("transaction id must be a positive number")
	ErrNotCancellable = errors.New("transaction cannot be cancelled")
)
