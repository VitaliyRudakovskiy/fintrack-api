package repository

import (
	"context"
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

	return updated, nil
}
