package service

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (s *CategoryService) List(ctx context.Context) ([]category.Category, error) {
	categories, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	return categories, nil
}
