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

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token   string             `json:"token"`
	Profile profile.ProfileDTO `json:"profile"`
}
