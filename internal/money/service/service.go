package service

import (
	"context"
	"database/sql"
	categoryrepo "fintrack-api/internal/category/repository"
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
	category    categoryrepo.Repository
}

func NewService(db *sql.DB, money moneyrepo.Repository, category categoryrepo.Repository, transaction transactionrepo.Repository) *MoneyService {
	return &MoneyService{
		db:          db,
		money:       money,
		transaction: transaction,
		category:    category,
	}
}

var _ Service = (*MoneyService)(nil)
