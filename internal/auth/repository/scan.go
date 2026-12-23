package repository

import (
	"fintrack-api/internal/auth"
)

const authColumns = `id, profile_id, token_hash, expires_at, last_used_at, created_at`

type tokenScanner interface {
	Scan(dest ...any) error
}

func scanToken(scanner tokenScanner) (auth.Token, error) {
	var token auth.Token

	err := scanner.Scan(
		&token.ID,
		&token.ProfileID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.LastUsedAt,
		&token.CreatedAt,
	)
	if err != nil {
		return auth.Token{}, err
	}

	return token, nil
}
