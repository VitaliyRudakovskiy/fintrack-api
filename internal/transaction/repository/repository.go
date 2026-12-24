package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/transaction"
)

type Repository interface {
	GetByID(ctx context.Context, id int64) (transaction.Transaction, error)
}

type TransactionRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

var _ Repository = (*TransactionRepository)(nil)
