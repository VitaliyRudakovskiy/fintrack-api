package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/idempotency"
	"fmt"
)

func (r *IdempotencyRepository) GetTx(ctx context.Context, tx *sql.Tx, profileID int64, operation, key string) (idempotency.StoredKey, error) {
	const query = `
		SELECT request_hash, resource_id, expires_at FROM idempotency_keys
		WHERE profile_id = $1 AND operation = $2 AND idempotency_key = $3
	`

	var stored idempotency.StoredKey
	err := tx.QueryRowContext(ctx, query, profileID, operation, key).Scan(
		&stored.RequestHash,
		&stored.ResourceID,
		&stored.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return idempotency.StoredKey{}, idempotency.ErrNotFound
	}
	if err != nil {
		return idempotency.StoredKey{}, fmt.Errorf("get idempotency key: %w", err)
	}

	return stored, nil
}
