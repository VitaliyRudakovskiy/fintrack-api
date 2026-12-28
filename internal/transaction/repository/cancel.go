package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (r *TransactionRepository) CancelTx(ctx context.Context, tx *sql.Tx, id int64) (transaction.Transaction, error) {
	query := fmt.Sprintf(
		`UPDATE transactions SET cancelled_at = now()
		WHERE id = $1 AND cancelled_at IS NULL RETURNING %s`, transactionColumns)

	row := tx.QueryRowContext(ctx, query, id)
	tran, err := scanTransaction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return transaction.Transaction{}, transaction.ErrNotFound
	}
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("scan transaction: %w", err)
	}

	return tran, nil
}
