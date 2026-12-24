package repository

import (
	"database/sql"
	"errors"
	"fintrack-api/internal/category"
	"fintrack-api/internal/platform"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

const categoryColumns = `id, name, type, icon, color, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCategory(scanner rowScanner) (category.Category, error) {
	var cat category.Category

	err := scanner.Scan(
		&cat.ID,
		&cat.Name,
		&cat.Type,
		&cat.Icon,
		&cat.Color,
		&cat.CreatedAt,
		&cat.UpdatedAt,
	)
	if err != nil {
		return category.Category{}, err
	}

	return cat, nil
}

func mapInsertError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == platform.PGDuplicate {
		return category.ErrConflict
	}
	return fmt.Errorf("insert category: %w", err)
}

func mapUpdateError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return category.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
}
