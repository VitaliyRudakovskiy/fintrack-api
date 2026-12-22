package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (s *ProfileService) GetByID(ctx context.Context, id int64) (p.Profile, error) {
	if id <= 0 {
		return p.Profile{}, p.ErrInvalidId
	}

	profile, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return p.Profile{}, fmt.Errorf("get profile: %w", err)
	}

	return profile, nil
}
