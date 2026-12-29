package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
	"strings"
)

func (s *GoalService) Create(ctx context.Context, in goal.CreateGoal) (goal.Goal, error) {
	in.Name = strings.TrimSpace(in.Name)

	if err := validate(in); err != nil {
		return goal.Goal{}, err
	}

	created, err := s.repo.Create(ctx, in)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("create goal: %w", err)
	}

	return created, nil
}
