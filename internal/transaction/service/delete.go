package service

import (
	"context"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *TransactionService) Delete(ctx context.Context, id, actorID int64) error {
	if id <= 0 {
		return transaction.ErrInvalidId
	}

	err := s.money.CancelTransaction(ctx, id, actorID)
	if err != nil {
		return fmt.Errorf("cancel transaction: %w", err)
	}

	return nil
}
