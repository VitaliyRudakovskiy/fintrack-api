package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/money"
	"fmt"
)

func (r *MoneyRepository) ChangeSavingsBalanceTx(ctx context.Context, tx *sql.Tx, delta int64) (int64, error) {
	const query = `
		UPDATE savings SET balance_cents = balance_cents + $1, updated_at = now()
		WHERE id = 1 AND balance_cents + $1 >= 0 RETURNING balance_cents
	`

	var balance int64
	err := tx.QueryRowContext(ctx, query, delta).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, money.ErrInsufficientFunds
	}
	if err != nil {
		return 0, fmt.Errorf("change savings balance: %w", err)
	}

	return balance, nil
}
