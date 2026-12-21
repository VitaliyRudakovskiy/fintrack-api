package repository

import (
	"context"
	"database/sql"
	"errors"
	p "fintrack-api/internal/profile"
	"fmt"
	"time"
)

func (r *ProfileRepository) UpdatePasswordHash(ctx context.Context, id int64, hash string, updatedAt time.Time) (p.Profile, error) {
	query := fmt.Sprintf(
		"UPDATE profiles SET password_hash = $1, updated_at = $2 WHERE id = $3 RETURNING %s",
		profileColumns,
	)

	updated, err := scanProfile(r.db.QueryRowContext(ctx, query, hash, updatedAt, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p.Profile{}, p.ErrNotFound
	}
	if err != nil {
		return p.Profile{}, fmt.Errorf("update password hash: %w", err)
	}

	return updated, nil
}
