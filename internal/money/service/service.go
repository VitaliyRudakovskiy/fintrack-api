package service

import (
	"context"
	"database/sql"
	moneyrepo "fintrack-api/internal/money/repository"
	"fintrack-api/internal/transaction"
	transactionrepo "fintrack-api/internal/transaction/repository"
)

type Service interface {
	CreateTransaction(ctx context.Context, in transaction.CreateTransaction) (transaction.Transaction, error)
}

type MoneyService struct {
	db          *sql.DB
	money       moneyrepo.Repository
	transaction transactionrepo.Repository
}

func NewService(db *sql.DB, money moneyrepo.Repository, transaction transactionrepo.Repository) *MoneyService {
	return &MoneyService{
		db:          db,
		money:       money,
		transaction: transaction,
	}
}

var _ Service = (*MoneyService)(nil)
