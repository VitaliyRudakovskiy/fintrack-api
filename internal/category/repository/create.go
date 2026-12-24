package repository

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
	"time"
)

func (r *CategoryRepository) Create(ctx context.Context, in category.CreateCategory) (category.Category, error) {
	query := fmt.Sprintf(
		`INSERT INTO categories (name, type, icon, color, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING %s
		`, categoryColumns)

	now := time.Now()
	row := r.db.QueryRowContext(ctx, query, in.Name, in.Type, in.Icon, in.Color, now, now)

	created, err := scanCategory(row)
	if err != nil {
		return category.Category{}, mapInsertError(err)
	}

	return created, nil
}
