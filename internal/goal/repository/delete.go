package repository

import (
	"context"
	"errors"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *GoalRepository) Delete(ctx context.Context, id int64) error {
	const query = "DELETE FROM savings_goals WHERE id = $1 AND current_cents = 0"

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && slices.Contains(platform.PGRestricted, pgErr.Code) {
			return goal.ErrInUse
		}
		return fmt.Errorf("delete goal: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete goal: %w", err)
	}
	if affected == 0 {
		if _, err := r.GetByID(ctx, id); err != nil {
			return err
		}
		return goal.ErrInUse
	}

	return nil
}
