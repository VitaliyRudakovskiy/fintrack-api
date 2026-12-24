package repository

import "fintrack-api/internal/transaction"

const transactionColumns = "id, amount_cents, type, category_id, date, note, author_id, source, created_at, cancelled_at"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(scanner rowScanner) (transaction.Transaction, error) {
	var tran transaction.Transaction

	err := scanner.Scan(
		&tran.ID,
		&tran.AmountCents,
		&tran.Type,
		&tran.CategoryID,
		&tran.Date,
		&tran.Note,
		&tran.AuthorID,
		&tran.Source,
		&tran.CreatedAt,
		&tran.CancelledAt,
	)
	if err != nil {
		return transaction.Transaction{}, err
	}

	return tran, nil
}
