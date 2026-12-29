package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) GetByID(ctx context.Context, id int64) (goal.Goal, error) {
	query := fmt.Sprintf("SELECT %s FROM savings_goals WHERE id = $1", goalColumns)

	g, err := scanGoal(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return goal.Goal{}, goal.ErrNotFound
	}
	if err != nil {
		return goal.Goal{}, fmt.Errorf("get by id: %w", err)
	}

	return g, nil
}
