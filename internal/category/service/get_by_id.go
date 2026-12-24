package service

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (s *CategoryService) GetByID(ctx context.Context, id int64) (category.Category, error) {
	if id <= 0 {
		return category.Category{}, category.ErrInvalidId
	}

	found, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return category.Category{}, fmt.Errorf("get category: %w", err)
	}

	return found, nil
}
