package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/goal"
	"fmt"
)

func (r *GoalRepository) ChangeCurrentTx(ctx context.Context, tx *sql.Tx, id, delta int64) error {
	const query = "UPDATE savings_goals SET current_cents = current_cents + $1, updated_at = now() WHERE id = $2"

	result, err := tx.ExecContext(ctx, query, delta, id)
	if err != nil {
		return fmt.Errorf("update goal: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return goal.ErrNotFound
	}

	return nil
}
