package service

import (
	"context"
	moneysvc "fintrack-api/internal/money/service"
	"fintrack-api/internal/transaction"
	transactionrepo "fintrack-api/internal/transaction/repository"
	"time"
	_ "time/tzdata"
)

type Service interface {
	Create(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error)
	GetByID(ctx context.Context, id int64) (transaction.Transaction, error)
	List(ctx context.Context, filter transaction.Filter) ([]transaction.Transaction, error)
	Delete(ctx context.Context, id, actorID int64) error
	SpendSavings(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error)
}

type TransactionService struct {
	repo     transactionrepo.Repository
	money    moneysvc.Service
	now      func() time.Time
	location *time.Location
}

func NewService(repo transactionrepo.Repository, money moneysvc.Service) (*TransactionService, error) {
	location, err := time.LoadLocation("Europe/Minsk")
	if err != nil {
		return nil, err
	}

	return &TransactionService{
		repo:  repo,
		money: money,
		now: func() time.Time {
			return time.Now().UTC()
		},
		location: location,
	}, nil
}

var _ Service = (*TransactionService)(nil)
