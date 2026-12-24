package repository

import (
	"errors"
	"fmt"

	"fintrack-api/internal/platform"
	p "fintrack-api/internal/profile"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const profileColumns = `id, name, login, password_hash, color, balance_cents, salary_dates, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProfile(scanner rowScanner) (p.Profile, error) {
	var (
		found       p.Profile
		salaryDates pgtype.FlatArray[int32]
	)

	err := scanner.Scan(
		&found.ID,
		&found.Name,
		&found.Login,
		&found.PasswordHash,
		&found.Color,
		&found.BalanceCents,
		&salaryDates,
		&found.CreatedAt,
		&found.UpdatedAt,
	)
	if err != nil {
		return p.Profile{}, err
	}

	found.SalaryDates = int32SliceToInt(salaryDates)
	return found, nil
}

func intSliceToInt32(src []int) pgtype.FlatArray[int32] {
	if len(src) == 0 {
		return pgtype.FlatArray[int32]{}
	}

	dst := make(pgtype.FlatArray[int32], len(src))
	for i, v := range src {
		dst[i] = int32(v)
	}
	return dst
}

func int32SliceToInt(src pgtype.FlatArray[int32]) []int {
	if len(src) == 0 {
		return []int{}
	}

	dst := make([]int, len(src))
	for i, v := range src {
		dst[i] = int(v)
	}
	return dst
}

func mapInsertError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == platform.PGDuplicate {
		return p.ErrConflict
	}
	return fmt.Errorf("insert profile: %w", err)
}
