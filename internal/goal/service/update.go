package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
	"strings"
)

func (s *GoalService) Update(ctx context.Context, id int64, in goal.CreateGoal) (goal.Goal, error) {
	if id <= 0 {
		return goal.Goal{}, goal.ErrInvalidID
	}

	in.Name = strings.TrimSpace(in.Name)

	if err := validate(in); err != nil {
		return goal.Goal{}, err
	}

	updated, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("update goal: %w", err)
	}

	return updated, nil
}
