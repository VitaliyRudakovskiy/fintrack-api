package profile

import "errors"

var (
	ErrConflict    = errors.New("profile already exists")
	ErrMaxProfiles = errors.New("maximum amount of profiles exceeded")
	ErrNotFound    = errors.New("profile not found")
	ErrValidation  = errors.New("profile validation failed")
)
