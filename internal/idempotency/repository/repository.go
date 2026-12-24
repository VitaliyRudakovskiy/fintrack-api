package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
)

type Repository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, in idempotency.CreateKey) (bool, error)
}

type IdempotencyRepository struct{}

func NewRepository() *IdempotencyRepository {
	return &IdempotencyRepository{}
}

var _ Repository = (*IdempotencyRepository)(nil)
