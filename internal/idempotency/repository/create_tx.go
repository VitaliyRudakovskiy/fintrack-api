package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
	"fmt"
)

func (r *IdempotencyRepository) CreateTx(ctx context.Context, tx *sql.Tx, in idempotency.CreateKey) (bool, error) {
	const query = `
		INSERT INTO idempotency_keys (profile_id, operation, idempotency_key, request_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (profile_id, operation, idempotency_key) DO NOTHING
	`

	result, err := tx.ExecContext(
		ctx,
		query,
		in.ProfileID,
		in.Operation,
		in.Key,
		in.RequestHash,
		in.ExpiresAt,
	)
	if err != nil {
		return false, fmt.Errorf("insert idempotency key: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}

	return affected == 1, nil
}
