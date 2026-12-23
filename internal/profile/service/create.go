package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *ProfileService) Create(ctx context.Context, in p.CreateProfileInput) (p.Profile, error) {
	normalized := in
	normalized.Name = strings.TrimSpace(in.Name)
	normalized.Login = normalizeLogin(in.Login)
	normalized.Color = strings.ToUpper(strings.TrimSpace(in.Color))

	if in.SalaryDates != nil {
		dates := slices.Clone(in.SalaryDates)
		slices.Sort(dates)
		normalized.SalaryDates = dates
	}

	if err := validateProfileInput(normalized); err != nil {
		return p.Profile{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(normalized.Password), bcrypt.DefaultCost)
	if err != nil {
		return p.Profile{}, fmt.Errorf("hash password: %w", err)
	}

	created, err := s.repo.Create(ctx, p.CreateProfile{
		Name:         normalized.Name,
		Login:        normalized.Login,
		Color:        normalized.Color,
		PasswordHash: string(hash),
		SalaryDates:  normalized.SalaryDates,
	})
	if err != nil {
		return p.Profile{}, fmt.Errorf("create profile: %w", err)
	}

	return created, nil
}
