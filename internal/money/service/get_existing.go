package service

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *MoneyService) getExisting(ctx context.Context, tran *sql.Tx, profileID int64, key, hash string) (transaction.Transaction, bool, error) {
	stored, err := s.idempotency.GetTx(ctx, tran, profileID, operationCreateTransaction, key)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get stored key: %w", err)
	}

	if stored.RequestHash != hash {
		return transaction.Transaction{}, false, idempotency.ErrConflict
	}

	if stored.ResourceID == nil {
		return transaction.Transaction{}, false, idempotency.ErrNoResult
	}

	err = tran.Rollback()
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("rollback transaction: %w", err)
	}

	found, err := s.transaction.GetByID(ctx, *stored.ResourceID)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get transaction by id: %w", err)
	}

	return found, false, nil
}
