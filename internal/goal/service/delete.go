package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
)

func (s *GoalService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return goal.ErrInvalidID
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete goal: %w", err)
	}

	return nil
}
