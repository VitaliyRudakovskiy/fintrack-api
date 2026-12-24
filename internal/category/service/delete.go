package service

import (
	"context"
	"fintrack-api/internal/category"
	"fmt"
)

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return category.ErrInvalidId
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	return nil
}
