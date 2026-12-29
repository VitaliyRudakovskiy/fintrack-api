package money

import "errors"

var (
	ErrEntryNotFound     = errors.New("ledger entry not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrValidation        = errors.New("money validation failed")
)
