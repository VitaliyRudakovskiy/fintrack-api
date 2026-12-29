package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) ArchiveTx(ctx context.Context, tx *sql.Tx, id int64) (goal.Goal, error) {
	query := fmt.Sprintf(`
		UPDATE savings_goals SET archived_amount_cents = current_cents, current_cents = 0,
		status = 'archived', archived_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'active' RETURNING %s
	`, goalColumns)

	archived, err := scanGoal(tx.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return goal.Goal{}, goal.ErrNotFound
	}
	if err != nil {
		return goal.Goal{}, fmt.Errorf("archive goal: %w", err)
	}

	return archived, nil
}
