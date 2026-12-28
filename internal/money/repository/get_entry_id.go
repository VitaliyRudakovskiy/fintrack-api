package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/money"
	"fmt"
)

func (r *MoneyRepository) GetEntryIDByTransactionTx(ctx context.Context, tx *sql.Tx, transactionID int64) (int64, error) {
	const query = "SELECT id FROM ledger_entries WHERE related_transaction_id = $1 AND reversal_of_id IS NULL"

	var id int64
	err := tx.QueryRowContext(ctx, query, transactionID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, money.ErrEntryNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("scan id for reversal transaction: %w", err)
	}

	return id, nil
}
