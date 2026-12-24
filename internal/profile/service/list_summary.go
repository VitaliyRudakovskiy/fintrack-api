package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (s *ProfileService) ListSummary(ctx context.Context) ([]p.ProfileDTO, error) {
	profiles, err := s.repo.ListSummary(ctx)

	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}

	return profiles, nil
}
