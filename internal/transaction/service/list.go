package service

import (
	"context"
	"fintrack-api/internal/transaction"
	"fmt"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

func (s *TransactionService) List(ctx context.Context, filter transaction.Filter) ([]transaction.Transaction, error) {
	if filter.Limit == 0 {
		filter.Limit = defaultLimit
	}

	err := validateFilter(filter)
	if err != nil {
		return nil, err
	}

	transactions, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	return transactions, nil
}
