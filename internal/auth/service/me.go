package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (s *AuthService) Me(ctx context.Context, profileID int64) (p.Profile, error) {
	profile, err := s.profiles.GetByID(ctx, profileID)
	if err != nil {
		return p.Profile{}, fmt.Errorf("get by id: %w", err)
	}

	return profile, nil
}
