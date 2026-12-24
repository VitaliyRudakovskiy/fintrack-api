package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/category"
)

type Repository interface {
	Create(ctx context.Context, in category.CreateCategory) (category.Category, error)
	GetByID(ctx context.Context, id int64) (category.Category, error)
	GetByIDForShareTx(ctx context.Context, tx *sql.Tx, id int64) (category.Category, error)
	List(ctx context.Context) ([]category.Category, error)
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, id int64, in category.CreateCategory) (category.Category, error)
}

type CategoryRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

var _ Repository = (*CategoryRepository)(nil)
