package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/money"
	"fmt"
)

func (r *MoneyRepository) CreateEntryTx(ctx context.Context, tx *sql.Tx, entry money.LedgerEntry) error {
	const query = `
		INSERT INTO ledger_entries (type, amount_cents, container, note, author_id, profile_id, goal_id, related_transaction_id, reversal_of_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := tx.ExecContext(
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
	)
	if err != nil {
		return fmt.Errorf("create ledger entry: %w", err)
	}

	return nil
}
