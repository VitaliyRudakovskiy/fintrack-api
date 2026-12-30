package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/money"
)

type Repository interface {
	ChangePersonalBalanceTx(ctx context.Context, tx *sql.Tx, profileID, delta int64) error
	CreateEntryTx(ctx context.Context, tx *sql.Tx, entry money.LedgerEntry) (int64, error)
	GetEntryIDByTransactionTx(ctx context.Context, tx *sql.Tx, transactionID int64) (int64, error)
	ChangeSavingsBalanceTx(ctx context.Context, tx *sql.Tx, delta int64) (int64, error)
	GetSavings(ctx context.Context) (money.Savings, error)
	GetDepositEntryTx(ctx context.Context, tx *sql.Tx, id int64) (money.LedgerEntry, error)
	GetGoalDepositEntryTx(ctx context.Context, tx *sql.Tx, id int64) (money.LedgerEntry, error)
	ListSavingsDeposits(ctx context.Context, page money.Page) ([]money.Deposit, error)
	ListGoalDeposits(ctx context.Context, goalID int64, page money.Page) ([]money.Deposit, error)
}

type MoneyRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *MoneyRepository {
	return &MoneyRepository{db: db}
}

var _ Repository = (*MoneyRepository)(nil)
