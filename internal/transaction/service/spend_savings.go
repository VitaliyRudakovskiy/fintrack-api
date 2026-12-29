package service

import (
	"context"
	"fintrack-api/internal/category"
	"fintrack-api/internal/transaction"
	"fmt"
	"strings"
)

func (s *TransactionService) SpendSavings(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error) {
	in.Note = strings.TrimSpace(in.Note)
	in.Type = category.Expense

	err := validateTransaction(key, in.Type, in.AmountCents, in.CategoryID, in.Date, s.today())
	if err != nil {
		return transaction.Transaction{}, false, err
	}

	tran, isNew, err := s.money.SpendSavings(ctx, key, in)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("spend savings: %w", err)
	}

	return tran, isNew, nil
}
