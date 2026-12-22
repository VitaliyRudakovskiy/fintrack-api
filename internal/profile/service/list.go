package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (s *ProfileService) List(ctx context.Context) ([]p.Profile, error) {
	profiles, err := s.repo.List(ctx)

	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}

	return profiles, nil
}
