package repository

import (
	"context"
	"fintrack-api/internal/money"
	"fmt"
	"time"
)

func (r *MoneyRepository) GetSavings(ctx context.Context) (money.Savings, error) {
	const query = "SELECT balance_cents, updated_at FROM savings WHERE id = 1"

	var balance int64
	var updatedAt time.Time

	err := r.db.QueryRowContext(ctx, query).Scan(&balance, &updatedAt)
	if err != nil {
		return money.Savings{}, fmt.Errorf("scanning savings: %w", err)
	}

	return money.Savings{
		BalanceCents: balance,
		UpdatedAt:    updatedAt,
	}, nil
}
