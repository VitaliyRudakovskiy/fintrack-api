package repository

import (
	"context"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) Create(ctx context.Context, in goal.CreateGoal) (goal.Goal, error) {
	query := fmt.Sprintf(`
		INSERT INTO savings_goals (name, target_cents)
		VALUES ($1, $2) RETURNING %s
	`, goalColumns)

	g, err := scanGoal(r.db.QueryRowContext(ctx, query, in.Name, in.TargetCents))
	if err != nil {
		return goal.Goal{}, fmt.Errorf("create goal: %w", err)
	}

	return g, nil
}
