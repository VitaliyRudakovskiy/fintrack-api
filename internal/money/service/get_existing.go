package service

import (
	"context"
	"database/sql"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *MoneyService) getExisting(ctx context.Context, tran *sql.Tx, id int64) (transaction.Transaction, bool, error) {
	err := tran.Rollback()
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("rollback transaction: %w", err)
	}

	found, err := s.transaction.GetByID(ctx, id)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get transaction by id: %w", err)
	}

	return found, false, nil
}
