package repository

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

func (r *ProfileRepository) ListSummary(ctx context.Context) ([]p.ProfileDTO, error) {
	query := fmt.Sprintf("SELECT %s FROM profiles ORDER BY id", profileColumns)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	profiles := make([]p.ProfileDTO, 0)
	for rows.Next() {
		item, err := scanProfile(rows)
		if err != nil {
			return nil, fmt.Errorf("scan profile: %w", err)
		}
		profiles = append(profiles, p.ToProfileDTO(item))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate profiles: %w", err)
	}

	return profiles, nil
}
