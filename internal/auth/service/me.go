package service

import (
	"context"
	"fintrack-api/internal/profile"
)

func (s *AuthService) Me(ctx context.Context, profileID int64) (profile.Profile, error) {
	return profile.Profile{}, nil
}
