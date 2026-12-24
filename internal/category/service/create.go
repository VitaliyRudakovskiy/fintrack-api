package service

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (s *CategoryService) Create(ctx context.Context, in category.CreateCategory) (category.Category, error) {
	valid := in
	valid.Name = normalizeName(valid.Name)
	valid.Color = normalizeColor(valid.Color)
	valid.Icon = normalizeIcon(valid.Icon)

	if err := validate(valid.Name, valid.Type, valid.Color); err != nil {
		return category.Category{}, err
	}

	created, err := s.repo.Create(ctx, valid)
	if err != nil {
		return category.Category{}, fmt.Errorf("create category: %w", err)
	}

	return created, nil
}
