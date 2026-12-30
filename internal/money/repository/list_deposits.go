package repository

import (
	"context"
	"fintrack-api/internal/money"
	"fmt"
)

// Отменённые пополнения и записи без пары (сделаны до миграции 015) в списки не попадают:
// отмена их не примет.
const listDepositsQuery = `
	SELECT e.id, e.amount_cents, e.note, e.author_id, e.created_at
	FROM ledger_entries e
	WHERE e.type = $1 AND e.container = $2 AND e.pair_entry_id IS NOT NULL
		AND ($3::BIGINT IS NULL OR e.goal_id = $3)
		AND NOT EXISTS (SELECT 1 FROM ledger_entries r WHERE r.reversal_of_id = e.id)
	ORDER BY e.created_at DESC, e.id DESC
	LIMIT $4 OFFSET $5
`

func (r *MoneyRepository) ListSavingsDeposits(ctx context.Context, page money.Page) ([]money.Deposit, error) {
	return r.listDeposits(ctx, money.EntrySavingsDeposit, money.ContainerSavings, nil, page)
}

func (r *MoneyRepository) ListGoalDeposits(ctx context.Context, goalID int64, page money.Page) ([]money.Deposit, error) {
	return r.listDeposits(ctx, money.EntryGoalDeposit, money.ContainerGoal, &goalID, page)
}

func (r *MoneyRepository) listDeposits(ctx context.Context, entryType, container string, goalID *int64, page money.Page) ([]money.Deposit, error) {
	rows, err := r.db.QueryContext(ctx, listDepositsQuery, entryType, container, goalID, page.Limit, page.Offset)
	if err != nil {
		return nil, fmt.Errorf("query deposits: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	deposits := make([]money.Deposit, 0)
	for rows.Next() {
		var d money.Deposit
		if err := rows.Scan(&d.ID, &d.AmountCents, &d.Note, &d.AuthorID, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan deposit: %w", err)
		}
		deposits = append(deposits, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deposits: %w", err)
	}

	return deposits, nil
}
