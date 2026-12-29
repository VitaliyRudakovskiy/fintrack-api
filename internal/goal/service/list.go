package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
)

func (s *GoalService) List(ctx context.Context) ([]goal.Goal, error) {
	goals, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}

	return goals, nil
}
