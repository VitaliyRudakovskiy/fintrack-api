package service

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (s *CategoryService) Update(ctx context.Context, id int64, in category.CreateCategory) (category.Category, error) {
	if id <= 0 {
		return category.Category{}, category.ErrInvalidId
	}

	valid := in
	valid.Name = normalizeName(valid.Name)
	valid.Color = normalizeColor(valid.Color)
	valid.Icon = normalizeIcon(valid.Icon)

	if err := validate(valid.Name, valid.Type, valid.Color); err != nil {
		return category.Category{}, err
	}

	updated, err := s.repo.Update(ctx, id, valid)
	if err != nil {
		return category.Category{}, fmt.Errorf("update category: %w", err)
	}

	return updated, nil
}
