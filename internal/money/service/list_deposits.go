package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/money"
	"fmt"
)

const (
	defaultDepositsLimit = 50
	maxDepositsLimit     = 100
)

func (s *MoneyService) ListSavingsDeposits(ctx context.Context, page money.Page) ([]money.Deposit, error) {
	page, err := normalizePage(page)
	if err != nil {
		return nil, err
	}

	deposits, err := s.money.ListSavingsDeposits(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("list savings deposits: %w", err)
	}

	return deposits, nil
}

func (s *MoneyService) ListGoalDeposits(ctx context.Context, goalID int64, page money.Page) ([]money.Deposit, error) {
	if goalID <= 0 {
		return nil, goal.ErrInvalidID
	}

	page, err := normalizePage(page)
	if err != nil {
		return nil, err
	}

	// Без этой проверки несуществующая цель выглядела бы как цель без пополнений.
	if _, err := s.goal.GetByID(ctx, goalID); err != nil {
		return nil, fmt.Errorf("get goal: %w", err)
	}

	deposits, err := s.money.ListGoalDeposits(ctx, goalID, page)
	if err != nil {
		return nil, fmt.Errorf("list goal deposits: %w", err)
	}

	return deposits, nil
}

func normalizePage(page money.Page) (money.Page, error) {
	if page.Limit == 0 {
		page.Limit = defaultDepositsLimit
	}

	if page.Limit < 1 || page.Limit > maxDepositsLimit {
		return money.Page{}, fmt.Errorf("limit must be between 1 and %d: %w", maxDepositsLimit, money.ErrValidation)
	}

	if page.Offset < 0 {
		return money.Page{}, fmt.Errorf("offset must be non negative: %w", money.ErrValidation)
	}

	return page, nil
}
