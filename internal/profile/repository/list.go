package repository

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (r *ProfileRepository) List(ctx context.Context) ([]p.Profile, error) {
	query := fmt.Sprintf("SELECT %s FROM profiles ORDER BY id", profileColumns)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	profiles := make([]p.Profile, 0)
	for rows.Next() {
		item, err := scanProfile(rows)
		if err != nil {
			return nil, fmt.Errorf("scan profile: %w", err)
		}
		profiles = append(profiles, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate profiles: %w", err)
	}

	return profiles, nil
}
