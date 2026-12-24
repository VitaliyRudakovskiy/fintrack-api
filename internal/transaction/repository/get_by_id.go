package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (r *TransactionRepository) GetByID(ctx context.Context, id int64) (transaction.Transaction, error) {
	query := fmt.Sprintf("SELECT %s FROM transactions WHERE id = $1", transactionColumns)

	tran, err := scanTransaction(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return transaction.Transaction{}, transaction.ErrNotFound
	}
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("get transaction by id: %w", err)
	}

	return tran, nil
}
