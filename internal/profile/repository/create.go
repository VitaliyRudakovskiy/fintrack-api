package repository

import (
	"context"
	p "fintrack-api/internal/profile"
	"fmt"
)

const duplicate = "23505"
const profileCreateLockKey int64 = 987165431245678

func (r *ProfileRepository) Create(ctx context.Context, data p.CreateProfile) (p.Profile, error) {
	transaction, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return p.Profile{}, err
	}
	defer func() {
		_ = transaction.Rollback()
	}()

	if _, err := transaction.ExecContext(
		ctx,
		"SELECT pg_advisory_xact_lock($1)",
		profileCreateLockKey,
	); err != nil {
		return p.Profile{}, fmt.Errorf("acquire advisory lock: %w", err)
	}

	var count int
	if err := transaction.QueryRowContext(ctx, "SELECT COUNT(*) FROM profiles").Scan(&count); err != nil {
		return p.Profile{}, fmt.Errorf("count profiles: %w", err)
	}
	if count >= 2 {
		return p.Profile{}, p.ErrMaxProfiles
	}

	query := fmt.Sprintf(`
			INSERT INTO profiles (name, login, password_hash, color, balance_cents, salary_dates)
			VALUES ($1, $2, $3, $4, 0, $5)
			RETURNING %s
		`, profileColumns)

	row := transaction.QueryRowContext(
		ctx,
		query,
		data.Name,
		data.Login,
		data.PasswordHash,
		data.Color,
		intSliceToInt32(data.SalaryDates),
	)

	created, err := scanProfile(row)
	if err != nil {
		return p.Profile{}, mapInsertError(err)
	}

	if err := transaction.Commit(); err != nil {
		return p.Profile{}, fmt.Errorf("commit tx: %w", err)
	}

	return created, nil
}
