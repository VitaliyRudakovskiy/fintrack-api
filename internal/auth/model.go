package auth

import (
	"fintrack-api/internal/profile"
	"time"
)

type Token struct {
	ID         int64
	ProfileID  int64
	TokenHash  string
	ExpiresAt  time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

type LoginResult struct {
	Token   string
	Profile profile.Profile
}
