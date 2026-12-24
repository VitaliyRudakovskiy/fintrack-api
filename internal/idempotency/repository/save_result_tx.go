package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
	"fmt"
)

func (r *IdempotencyRepository) SaveResultTx(ctx context.Context, tx *sql.Tx, in idempotency.SaveResult) error {
	const query = `
		UPDATE idempotency_keys
		SET resource_type = $1, resource_id = $2, response_status = $3
		WHERE profile_id = $4 AND operation = $5 AND idempotency_key = $6
	`

	result, err := tx.ExecContext(
		ctx,
		query,
		in.ResourceType,
		in.ResourceID,
		in.ResponseStatus,
		in.ProfileID,
		in.Operation,
		in.Key,
	)
	if err != nil {
		return fmt.Errorf("save key: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return idempotency.ErrNotFound
	}

	return nil
}
