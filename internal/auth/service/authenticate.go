package service

import (
	"context"
	"errors"
	"fintrack-api/internal/auth"
	"fmt"
)

func (s *AuthService) Authenticate(ctx context.Context, rawToken string) (int64, error) {
	if rawToken == "" {
		return 0, auth.ErrUnauthorized
	}

	now := s.now()
	token, err := s.repo.GetByHash(ctx, hashToken(rawToken), now)
	if errors.Is(err, auth.ErrNotFound) {
		return 0, auth.ErrUnauthorized
	}
	if err != nil {
		return 0, fmt.Errorf("get token: %w", err)
	}

	err = s.repo.TouchLastUsed(ctx, token.ID, now)
	if err != nil {
		s.logger.Warn("touch token last used",
			"token_id", token.ID,
			"error", err,
		)
	}

	return token.ProfileID, nil
}
