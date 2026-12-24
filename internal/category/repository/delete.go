package repository

import (
	"context"
	"errors"
	"fintrack-api/internal/category"
	"fintrack-api/internal/platform"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *CategoryRepository) Delete(ctx context.Context, id int64) error {
	const query = "DELETE FROM categories WHERE id = $1"

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && slices.Contains(platform.PGRestricted, pgErr.Code) {
			return category.ErrInUse
		}
		return fmt.Errorf("delete category: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if affected == 0 {
		return category.ErrNotFound
	}

	return nil
}
