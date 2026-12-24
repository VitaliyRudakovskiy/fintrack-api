package category

import "errors"

var (
	ErrNotFound   = errors.New("category not found")
	ErrConflict   = errors.New("category already exists")
	ErrValidation = errors.New("category validation failed")
	ErrInvalidId  = errors.New("category id must be a positive number")
	ErrInUse      = errors.New("category has related transactions")
)
