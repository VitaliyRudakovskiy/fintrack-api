package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func (s *ProfileService) ResetPassword(ctx context.Context, id int64, newPassword string) (p.Profile, error) {
	if id <= 0 {
		return p.Profile{}, p.ErrInvalidId
	}

	if err := validatePassword(newPassword); err != nil {
		return p.Profile{}, err
	}

	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return p.Profile{}, fmt.Errorf("get profile: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return p.Profile{}, fmt.Errorf("hash password: %w", err)
	}

	updated, err := s.repo.UpdatePasswordHash(ctx, id, string(hash), s.now())
	if err != nil {
		return p.Profile{}, fmt.Errorf("update password: %w", err)
	}

	if err := s.tokens.DeleteByProfileID(ctx, id); err != nil {
		return p.Profile{}, fmt.Errorf("revoke tokens: %w", err)
	}

	return updated, nil
}
