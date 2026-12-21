package repository

import (
	"context"
	"database/sql"
	"errors"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (r *ProfileRepository) GetByID(ctx context.Context, id int64) (p.Profile, error) {
	query := fmt.Sprintf("SELECT %s FROM profiles WHERE id = $1", profileColumns)

	found, err := scanProfile(r.db.QueryRowContext(ctx, query, id))

	if errors.Is(err, sql.ErrNoRows) {
		return p.Profile{}, p.ErrNotFound
	}
	if err != nil {
		return p.Profile{}, fmt.Errorf("get profile by id: %w", err)
	}

	return found, nil
}
