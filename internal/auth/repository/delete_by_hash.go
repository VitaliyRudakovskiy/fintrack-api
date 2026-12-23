package repository

import (
	"context"
	"fmt"
)

func (r *AuthRepository) DeleteByHash(ctx context.Context, tokenHash string) error {
	const query = "DELETE FROM api_tokens WHERE token_hash = $1"

	if _, err := r.db.ExecContext(ctx, query, tokenHash); err != nil {
		return fmt.Errorf("delete token by hash: %w", err)
	}

	return nil
}
