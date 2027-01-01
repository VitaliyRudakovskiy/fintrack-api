package goal

import "errors"

var (
	ErrNotFound   = errors.New("goal not found")
	ErrValidation = errors.New("goal validation failed")
	ErrInvalidID  = errors.New("goal id must be a positive number")
	ErrArchived   = errors.New("goal is archived")
	ErrInUse      = errors.New("goal has money or operation history")
	ErrChanged    = errors.New("goal amount has changed")
)
