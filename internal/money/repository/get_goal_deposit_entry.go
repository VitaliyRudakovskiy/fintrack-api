package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/money"
	"fmt"
)

func (r *MoneyRepository) GetGoalDepositEntryTx(ctx context.Context, tx *sql.Tx, id int64) (money.LedgerEntry, error) {
	const query = `
		SELECT amount_cents, note, author_id, goal_id, pair_entry_id FROM ledger_entries
		WHERE id = $1 AND type = 'goal_deposit' AND container = 'goal' AND pair_entry_id IS NOT NULL
	`

	var entry money.LedgerEntry
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&entry.AmountCents,
		&entry.Note,
		&entry.AuthorID,
		&entry.GoalID,
		&entry.PairEntryID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return money.LedgerEntry{}, money.ErrDepositNotFound
	}
	if err != nil {
		return money.LedgerEntry{}, fmt.Errorf("scan ledger entry: %w", err)
	}

	return entry, nil
}
