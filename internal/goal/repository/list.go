package repository

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) List(ctx context.Context) ([]goal.Goal, error) {
	query := fmt.Sprintf("SELECT %s FROM savings_goals ORDER BY id", goalColumns)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	goals := make([]goal.Goal, 0)
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, fmt.Errorf("scan goal: %w", err)
		}
		goals = append(goals, g)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate goals: %w", err)
	}

	return goals, nil
}
