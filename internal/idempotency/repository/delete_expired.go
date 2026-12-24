package repository

import (
	"context"
	"database/sql"
	"fmt"
)

func (r *IdempotencyRepository) DeleteExpiredTx(ctx context.Context, tx *sql.Tx, profileID int64, operation, key string) error {
	const query = "DELETE FROM idempotency_keys WHERE profile_id = $1 AND operation = $2 AND idempotency_key = $3 AND expires_at <= now()"

	_, err := tx.ExecContext(ctx, query, profileID, operation, key)
	if err != nil {
		return fmt.Errorf("delete idempotency key: %w", err)
	}

	return nil
}
