package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/money"
)

type Repository interface {
	ChangePersonalBalanceTx(ctx context.Context, tx *sql.Tx, profileID, delta int64) error
	CreateEntryTx(ctx context.Context, tx *sql.Tx, entry money.LedgerEntry) error
}

type MoneyRepository struct{}

func NewRepository() *MoneyRepository {
	return &MoneyRepository{}
}

var _ Repository = (*MoneyRepository)(nil)
