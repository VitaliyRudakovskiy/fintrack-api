package service

import (
	"context"
	"database/sql"
	categoryrepo "fintrack-api/internal/category/repository"
	"fintrack-api/internal/goal"
	goalrepo "fintrack-api/internal/goal/repository"
	idempotencyrepo "fintrack-api/internal/idempotency/repository"
	"fintrack-api/internal/money"
	moneyrepo "fintrack-api/internal/money/repository"
	"fintrack-api/internal/transaction"
	transactionrepo "fintrack-api/internal/transaction/repository"
)

type Service interface {
	CreateTransaction(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error)
	CancelTransaction(ctx context.Context, id, actorID int64) error
	DepositSavings(ctx context.Context, key string, in money.SavingsDeposit) (int64, bool, error)
	SpendSavings(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error)
	GetSavings(ctx context.Context) (money.Savings, error)
	CancelSpend(ctx context.Context, id, actorID int64) error
	CancelDeposit(ctx context.Context, id, actorID int64) error
	DepositGoal(ctx context.Context, key string, in money.GoalDeposit) (int64, bool, error)
	ArchiveGoal(ctx context.Context, id, actorID int64, expectedCents *int64) (goal.Goal, error)
	CancelGoalDeposit(ctx context.Context, id, actorID int64) error
	OpeningBalance(ctx context.Context, key string, in money.OpeningBalance) (int64, bool, error)
	ListSavingsDeposits(ctx context.Context, page money.Page) ([]money.Deposit, error)
	ListGoalDeposits(ctx context.Context, goalID int64, page money.Page) ([]money.Deposit, error)
}

type MoneyService struct {
	db          *sql.DB
	money       moneyrepo.Repository
	transaction transactionrepo.Repository
	category    categoryrepo.Repository
	idempotency idempotencyrepo.Repository
	goal        goalrepo.Repository
}

func NewService(db *sql.DB, money moneyrepo.Repository, category categoryrepo.Repository, transaction transactionrepo.Repository, idempotency idempotencyrepo.Repository, goal goalrepo.Repository) *MoneyService {
	return &MoneyService{
		db:          db,
		money:       money,
		transaction: transaction,
		category:    category,
		idempotency: idempotency,
		goal:        goal,
	}
}

var _ Service = (*MoneyService)(nil)
