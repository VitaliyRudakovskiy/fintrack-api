package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
	"slices"
	"strings"
)

func (s *ProfileService) Create(ctx context.Context, in p.CreateProfile) (p.Profile, error) {
	normalized := in
	normalized.Name = strings.TrimSpace(in.Name)
	normalized.Login = normalizeLogin(in.Login)
	normalized.Color = strings.ToUpper(strings.TrimSpace(in.Color))

	if in.SalaryDates != nil {
		normalized.SalaryDates = slices.Clone(in.SalaryDates)
	}

	if err := validateProfile(normalized); err != nil {
		return p.Profile{}, err
	}

	created, err := s.repo.Create(ctx, normalized)
	if err != nil {
		return p.Profile{}, fmt.Errorf("create profile: %w", err)
	}

	return created, nil
}
