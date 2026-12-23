package repository

import (
	"context"
	"fintrack-api/internal/auth"
	"fmt"
	"time"
)

func (r *AuthRepository) Create(ctx context.Context, profileId int64, tokenHash string, expiresAt, createdAt time.Time) (auth.Token, error) {
	query := fmt.Sprintf(
		`INSERT INTO api_tokens (profile_id, token_hash, expires_at, created_at)
			VALUES ($1, $2, $3, $4) RETURNING %s`,
		authColumns,
	)

	token, err := scanToken(r.db.QueryRowContext(ctx, query, profileId, tokenHash, expiresAt, createdAt))
	if err != nil {
		return auth.Token{}, fmt.Errorf("create token: %w", err)
	}

	return token, nil
}
