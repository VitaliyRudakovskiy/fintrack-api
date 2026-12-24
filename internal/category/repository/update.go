package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/category"
	"fmt"
	"time"
)

func (r *CategoryRepository) Update(ctx context.Context, id int64, in category.CreateCategory) (category.Category, error) {
	query := fmt.Sprintf(
		`UPDATE categories SET name = $1, type = $2, icon = $3, color = $4, updated_at = $5
		WHERE id = $6 AND (type = $2 OR NOT EXISTS (SELECT 1 FROM transactions WHERE category_id = $6)) RETURNING %s`,
		categoryColumns)

	updated, err := scanCategory(r.db.QueryRowContext(ctx, query, in.Name, in.Type, in.Icon, in.Color, time.Now().UTC(), id))
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := r.GetByID(ctx, id); err != nil {
			return category.Category{}, err
		}
		return category.Category{}, category.ErrInUse
	}
	if err != nil {
		return category.Category{}, mapWriteError(err)
	}

	return updated, nil
}
