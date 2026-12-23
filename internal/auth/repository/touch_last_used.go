package repository

import (
	"context"
	"time"
)

func (r *AuthRepository) TouchLastUsed(ctx context.Context, id int64, at time.Time) error {
	return nil
}
