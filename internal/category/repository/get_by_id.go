package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/category"
	"fmt"
)

func (r *CategoryRepository) GetByID(ctx context.Context, id int64) (category.Category, error) {
	query := fmt.Sprintf("SELECT %s FROM categories WHERE id = $1", categoryColumns)

	cat, err := scanCategory(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return category.Category{}, category.ErrNotFound
	}
	if err != nil {
		return category.Category{}, fmt.Errorf("get category by id: %w", err)
	}

	return cat, nil
}
