package repository

import (
	"context"
	"fmt"
)

func (r *AuthRepository) DeleteByProfileID(ctx context.Context, profileID int64) error {
	const query = "DELETE FROM api_tokens WHERE profile_id = $1"

	if _, err := r.db.ExecContext(ctx, query, profileID); err != nil {
		return fmt.Errorf("delete token by profile_id: %w", err)
	}

	return nil
}
