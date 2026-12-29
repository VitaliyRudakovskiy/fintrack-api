package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/money"
	"fmt"
)

func (r *MoneyRepository) CreateEntryTx(ctx context.Context, tx *sql.Tx, entry money.LedgerEntry) (int64, error) {
	const query = `
		INSERT INTO ledger_entries
		(type, amount_cents, container, note, author_id, profile_id, goal_id, related_transaction_id, reversal_of_id, pair_entry_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	var id int64
	err := tx.QueryRowContext(
		ctx,
		query,
		entry.Type,
		entry.AmountCents,
		entry.Container,
		entry.Note,
		entry.AuthorID,
		entry.ProfileID,
		entry.GoalID,
		entry.RelatedTransactionID,
		entry.ReversalOfID,
		entry.PairEntryID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create ledger entry: %w", err)
	}

	return id, nil
}
