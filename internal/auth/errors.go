package auth

import "errors"

var (
	ErrNotFound            = errors.New("token not found")
	ErrCredentialsRequired = errors.New("login and password are required")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUnauthorized        = errors.New("not authorized")
)
