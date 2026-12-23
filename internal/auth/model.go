package auth

import "time"

type Token struct {
	ID         int64
	ProfileID  int64
	TokenHash  string
	ExpiresAt  time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}
