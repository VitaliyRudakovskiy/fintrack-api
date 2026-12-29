package service

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
	"fmt"
)

func (s *MoneyService) reserveKeyTx(ctx context.Context, tx *sql.Tx, in idempotency.CreateKey) (*int64, error) {
	err := s.idempotency.DeleteExpiredTx(ctx, tx, in.ProfileID, in.Operation, in.Key)
	if err != nil {
		return nil, fmt.Errorf("delete expired idempotency keys: %w", err)
	}

	isNew, err := s.idempotency.CreateTx(ctx, tx, in)
	if err != nil {
		return nil, fmt.Errorf("create idempotency key: %w", err)
	}

	if isNew {
		return nil, nil
	}

	stored, err := s.idempotency.GetTx(ctx, tx, in.ProfileID, in.Operation, in.Key)
	if err != nil {
		return nil, fmt.Errorf("get stored key: %w", err)
	}

	if stored.RequestHash != in.RequestHash {
		return nil, idempotency.ErrConflict
	}

	if stored.ResourceID == nil {
		return nil, idempotency.ErrNoResult
	}

	return stored.ResourceID, nil
}
