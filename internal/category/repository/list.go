package repository

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (r *CategoryRepository) List(ctx context.Context) ([]category.Category, error) {
	query := fmt.Sprintf("SELECT %s FROM categories ORDER BY id", categoryColumns)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	categories := make([]category.Category, 0)
	for rows.Next() {
		cat, err := scanCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, cat)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}

	return categories, nil
}
