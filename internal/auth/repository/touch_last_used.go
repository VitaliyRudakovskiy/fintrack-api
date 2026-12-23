package repository

import (
	"context"
	"fmt"
	"time"
)

const touchInterval = time.Minute

func (r *AuthRepository) TouchLastUsed(ctx context.Context, id int64, at time.Time) error {
	const query = `
			UPDATE api_tokens
			SET last_used_at = $2
			WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < $3)
		`

	threshold := at.Add(-touchInterval)
	if _, err := r.db.ExecContext(ctx, query, id, at, threshold); err != nil {
		return fmt.Errorf("touch token last used: %w", err)
	}

	return nil
}
