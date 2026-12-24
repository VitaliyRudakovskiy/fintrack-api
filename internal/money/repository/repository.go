package repository

import (
	"context"
	"database/sql"
)

type Repository interface {
	ChangePersonalBalanceTx(ctx context.Context, tx *sql.Tx, profileID, delta int64) error
}

type MoneyRepository struct{}

func NewRepository() *MoneyRepository {
	return &MoneyRepository{}
}

var _ Repository = (*MoneyRepository)(nil)
