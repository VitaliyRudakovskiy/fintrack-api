package service

import (
	"context"
	"fintrack-api/internal/transaction"
	"fmt"
	"strings"
	"time"
)

func (s *TransactionService) Create(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error) {
	in.Note = strings.TrimSpace(in.Note)
	in.Source = transaction.SourceManual

	year, month, day := s.now().In(s.location).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	err := validateTransaction(key, in.Type, in.AmountCents, in.CategoryID, in.Date, today)
	if err != nil {
		return transaction.Transaction{}, false, err
	}

	tran, isNew, err := s.money.CreateTransaction(ctx, key, in)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("create transaction: %w", err)
	}

	return tran, isNew, nil
}
