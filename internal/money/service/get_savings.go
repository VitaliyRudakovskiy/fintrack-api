package service

import (
	"context"
	"fintrack-api/internal/money"
	"fmt"
)

func (s *MoneyService) GetSavings(ctx context.Context) (money.Savings, error) {
	savings, err := s.money.GetSavings(ctx)
	if err != nil {
		return money.Savings{}, fmt.Errorf("get savings: %w", err)
	}

	return savings, nil
}
