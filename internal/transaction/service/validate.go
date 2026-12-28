package service

import (
	"fintrack-api/internal/category"
	"fintrack-api/internal/transaction"
	"fmt"
	"time"
)

func validateTransaction(key, trType string, cents, catID int64, date, today time.Time) error {
	if key == "" {
		return fmt.Errorf("key is required: %w", transaction.ErrValidation)
	}

	if cents <= 0 {
		return fmt.Errorf("cents amount must be positive: %w", transaction.ErrValidation)
	}

	if trType != category.Expense && trType != category.Income {
		return fmt.Errorf("type must be income or expense: %w", transaction.ErrValidation)
	}

	if catID <= 0 {
		return fmt.Errorf("category id must be positive: %w", transaction.ErrValidation)
	}

	if date.IsZero() || date.After(today) {
		return fmt.Errorf("date is invalid: %w", transaction.ErrValidation)
	}

	return nil
}

func validateFilter(f transaction.Filter) error {
	if f.Limit < 1 || f.Limit > maxLimit {
		return fmt.Errorf("filter: limit must be between 1 and %d: %w", maxLimit, transaction.ErrValidation)
	}

	if f.Offset < 0 {
		return fmt.Errorf("filter: offset must be non negative: %w", transaction.ErrValidation)
	}

	if f.Type != nil {
		if *f.Type != category.Expense && *f.Type != category.Income {
			return fmt.Errorf("filter: type must be income or expense: %w", transaction.ErrValidation)
		}
	}

	if f.CategoryID != nil {
		if *f.CategoryID <= 0 {
			return fmt.Errorf("filter: category id must be positive: %w", transaction.ErrValidation)
		}
	}

	if f.AuthorID != nil {
		if *f.AuthorID <= 0 {
			return fmt.Errorf("filter: author id must be positive: %w", transaction.ErrValidation)
		}
	}

	if f.From != nil && f.To != nil {
		if f.From.After(*f.To) {
			return fmt.Errorf("filter: from date must be less or equal than to date: %w", transaction.ErrValidation)
		}
	}

	return nil
}
