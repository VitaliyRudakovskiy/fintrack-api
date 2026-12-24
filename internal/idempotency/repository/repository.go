package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/idempotency"
)

type Repository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, in idempotency.CreateKey) (bool, error)
	GetTx(ctx context.Context, tx *sql.Tx, profileID int64, operation, key string) (idempotency.StoredKey, error)
	SaveResultTx(ctx context.Context, tx *sql.Tx, in idempotency.SaveResult) error
	DeleteExpiredTx(ctx context.Context, tx *sql.Tx, profileID int64, operation, key string) error
}

type IdempotencyRepository struct{}

func NewRepository() *IdempotencyRepository {
	return &IdempotencyRepository{}
}

var _ Repository = (*IdempotencyRepository)(nil)
