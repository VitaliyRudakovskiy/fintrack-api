package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
)

func (s *GoalService) GetByID(ctx context.Context, id int64) (goal.Goal, error) {
	if id <= 0 {
		return goal.Goal{}, goal.ErrInvalidID
	}

	found, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("get goal: %w", err)
	}

	return found, nil
}
