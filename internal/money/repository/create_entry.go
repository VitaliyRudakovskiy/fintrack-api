package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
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
		return 0, mapWriteError(err)
	}

	return id, nil
}

func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == platform.PGDuplicate {
		return money.ErrAlreadyReversed
	}
	return fmt.Errorf("create ledger entry: %w", err)
}
