package repository

import (
	"context"
	"database/sql"
	"errors"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (r *ProfileRepository) GetByLogin(ctx context.Context, login string) (p.Profile, error) {
	query := fmt.Sprintf("SELECT %s FROM profiles WHERE login = $1", profileColumns)

	found, err := scanProfile(r.db.QueryRowContext(ctx, query, login))

	if errors.Is(err, sql.ErrNoRows) {
		return p.Profile{}, p.ErrNotFound
	}
	if err != nil {
		return p.Profile{}, fmt.Errorf("get profile by login: %w", err)
	}

	return found, nil
}
