package service

import (
	"context"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *TransactionService) GetByID(ctx context.Context, id int64) (transaction.Transaction, error) {
	if id <= 0 {
		return transaction.Transaction{}, transaction.ErrInvalidId
	}

	tr, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("get by id: %w", err)
	}
	if tr.CancelledAt != nil {
		return transaction.Transaction{}, fmt.Errorf("get by id: %w", transaction.ErrNotFound)
	}

	return tr, nil
}
