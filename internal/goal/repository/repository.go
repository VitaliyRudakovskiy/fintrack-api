package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/goal"
)

type Repository interface {
	Create(ctx context.Context, in goal.CreateGoal) (goal.Goal, error)
	List(ctx context.Context) ([]goal.Goal, error)
	GetByID(ctx context.Context, id int64) (goal.Goal, error)
	Update(ctx context.Context, id int64, in goal.CreateGoal) (goal.Goal, error)
	GetByIDForUpdateTx(ctx context.Context, tx *sql.Tx, id int64) (goal.Goal, error)
	ChangeCurrentTx(ctx context.Context, tx *sql.Tx, id, delta int64) error
	ArchiveTx(ctx context.Context, tx *sql.Tx, id int64) (goal.Goal, error)
	Delete(ctx context.Context, id int64) error
}

type GoalRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

var _ Repository = (*GoalRepository)(nil)
