package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
	"strings"
)

func (s *ProfileService) Update(ctx context.Context, id int64, passHash string) (p.Profile, error) {
	if id <= 0 {
		return p.Profile{}, p.ErrInvalidId
	}

	hash := strings.TrimSpace(passHash)
	if hash == "" {
		return p.Profile{}, fmt.Errorf("%w: password hash is required", p.ErrValidation)
	}

	updated, err := s.repo.UpdatePasswordHash(ctx, id, passHash, s.now())
	if err != nil {
		return p.Profile{}, fmt.Errorf("update password: %w", err)
	}

	return updated, nil
}
