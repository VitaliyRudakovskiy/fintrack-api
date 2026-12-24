package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (r *TransactionRepository) CreateTx(ctx context.Context, tx *sql.Tx, in transaction.CreateTransaction) (transaction.Transaction, error) {
	query := fmt.Sprintf(`
		INSERT INTO transactions (amount_cents, type, category_id, date, note, author_id, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING %s`,
		transactionColumns)

	row := tx.QueryRowContext(ctx, query, in.AmountCents, in.Type, in.CategoryID, in.Date, in.Note, in.AuthorID, in.Source)
	tran, err := scanTransaction(row)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("scan transaction: %w", err)
	}

	return tran, nil
}
