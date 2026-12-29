package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) Update(ctx context.Context, id int64, in goal.CreateGoal) (goal.Goal, error) {
	query := fmt.Sprintf(`
		UPDATE savings_goals SET name = $1, target_cents = $2, updated_at = now()
		WHERE id = $3 AND status = 'active' RETURNING %s
	`, goalColumns)

	g, err := scanGoal(r.db.QueryRowContext(ctx, query, in.Name, in.TargetCents, id))
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := r.GetByID(ctx, id); err != nil {
			return goal.Goal{}, err
		}
		return goal.Goal{}, goal.ErrArchived
	}
	if err != nil {
		return goal.Goal{}, fmt.Errorf("update goal: %w", err)
	}

	return g, nil
}
