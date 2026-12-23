package service

import (
	"context"
	"fmt"
)

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	err := s.repo.DeleteByHash(ctx, hashToken(rawToken))
	if err != nil {
		return fmt.Errorf("deleting token: %w", err)
	}

	return nil
}
