package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/profile"
	"fmt"
)

func (r *MoneyRepository) ChangePersonalBalanceTx(ctx context.Context, tx *sql.Tx, profileID, delta int64) error {
	const query = "UPDATE profiles SET balance_cents = balance_cents + $1, updated_at = now() WHERE id = $2"

	result, err := tx.ExecContext(ctx, query, delta, profileID)
	if err != nil {
		return fmt.Errorf("change balance: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return profile.ErrNotFound
	}

	return nil
}
