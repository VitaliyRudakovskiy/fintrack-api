package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/transaction"
)

type Repository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, in transaction.CreateTransaction) (transaction.Transaction, error)
	GetByID(ctx context.Context, id int64) (transaction.Transaction, error)
	List(ctx context.Context, filter transaction.Filter) ([]transaction.Transaction, error)
	CancelTx(ctx context.Context, tx *sql.Tx, id int64) (transaction.Transaction, error)
}

type TransactionRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

var _ Repository = (*TransactionRepository)(nil)
