package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (s *ProfileService) GetByLogin(ctx context.Context, login string) (p.Profile, error) {
	normalized := normalizeLogin(login)

	if normalized == "" {
		return p.Profile{}, p.ErrInvalidLogin
	}

	prof, err := s.repo.GetByLogin(ctx, normalized)
	if err != nil {
		return p.Profile{}, fmt.Errorf("get by login: %w", err)
	}

	return prof, nil
}
