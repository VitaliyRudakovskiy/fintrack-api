package repository

import (
	"context"
	"database/sql"
	"errors"
	"fintrack-api/internal/auth"
	"fmt"
	"time"
)

func (r *AuthRepository) GetByHash(ctx context.Context, tokenHash string, now time.Time) (auth.Token, error) {
	query := fmt.Sprintf("SELECT %s FROM api_tokens WHERE token_hash = $1 AND expires_at > $2", authColumns)

	token, err := scanToken(r.db.QueryRowContext(ctx, query, tokenHash, now))
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Token{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.Token{}, fmt.Errorf("get by hash: %w", err)
	}

	return token, nil
}
