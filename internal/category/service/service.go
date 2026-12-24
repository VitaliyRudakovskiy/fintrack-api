package service

import (
	"context"
	"fintrack-api/internal/category"
	"fintrack-api/internal/category/repository"
)

type Service interface {
	Create(ctx context.Context, in category.CreateCategory) (category.Category, error)
	GetByID(ctx context.Context, id int64) (category.Category, error)
	List(ctx context.Context) ([]category.Category, error)
	Update(ctx context.Context, id int64, in category.CreateCategory) (category.Category, error)
	Delete(ctx context.Context, id int64) error
}

type CategoryService struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *CategoryService {
	return &CategoryService{
		repo: repo,
	}
}

var _ Service = (*CategoryService)(nil)
