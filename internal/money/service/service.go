package service

import (
	"context"
	"database/sql"
	categoryrepo "fintrack-api/internal/category/repository"
	idempotencyrepo "fintrack-api/internal/idempotency/repository"
	moneyrepo "fintrack-api/internal/money/repository"
	"fintrack-api/internal/transaction"
	transactionrepo "fintrack-api/internal/transaction/repository"
)

type Service interface {
	CreateTransaction(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error)
	getExisting(ctx context.Context, tran *sql.Tx, profileID int64, key, hash string) (transaction.Transaction, bool, error)
}

type MoneyService struct {
	db          *sql.DB
	money       moneyrepo.Repository
	transaction transactionrepo.Repository
	category    categoryrepo.Repository
	idempotency idempotencyrepo.Repository
}

func NewService(db *sql.DB, money moneyrepo.Repository, category categoryrepo.Repository, transaction transactionrepo.Repository, idempotency idempotencyrepo.Repository) *MoneyService {
	return &MoneyService{
		db:          db,
		money:       money,
		transaction: transaction,
		category:    category,
		idempotency: idempotency,
	}
}

var _ Service = (*MoneyService)(nil)
