package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/category"
	"fmt"
)

func (r *CategoryRepository) GetByIDForShareTx(ctx context.Context, tx *sql.Tx, id int64) (category.Category, error) {
	query := fmt.Sprintf("SELECT %s FROM categories WHERE id = $1 FOR SHARE", categoryColumns)

	cat, err := scanCategory(tx.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return category.Category{}, category.ErrNotFound
	}
	if err != nil {
		return category.Category{}, fmt.Errorf("get category by id: %w", err)
	}

	return cat, nil
}
