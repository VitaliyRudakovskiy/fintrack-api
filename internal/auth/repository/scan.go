package repository

import (
	"database/sql"
	"fintrack-api/internal/auth"
)

const authColumns = `id, profile_id, token_hash, expires_at, last_used_at, created_at`

type tokenScanner interface {
	Scan(dest ...any) error
}

func scanToken(scanner tokenScanner) (auth.Token, error) {
	var (
		token      auth.Token
		lastUsedAt sql.NullTime
	)

	err := scanner.Scan(
		&token.ID,
		&token.ProfileID,
		&token.TokenHash,
		&token.ExpiresAt,
		&lastUsedAt,
		&token.CreatedAt,
	)
	if err != nil {
		return auth.Token{}, err
	}

	if lastUsedAt.Valid {
		t := lastUsedAt.Time
		token.LastUsedAt = &t
	}

	return token, nil
}
