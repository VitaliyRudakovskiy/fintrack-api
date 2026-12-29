package service

import (
	"context"
	"fintrack-api/internal/category"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/money"
	"fintrack-api/internal/transaction"
	"fmt"
	"net/http"
	"time"
)

const operationSpendSavings = "spend_savings"

func (s *MoneyService) SpendSavings(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error) {
	in.Type = category.Expense
	in.Source = transaction.SourceSavingsSpend

	hash, err := idempotency.Hash(in)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("hash new transaction body: %w", err)
	}

	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	existingID, err := s.reserveKeyTx(ctx, tran, idempotency.CreateKey{
		ProfileID:   in.AuthorID,
		Operation:   operationSpendSavings,
		Key:         key,
		RequestHash: hash,
		ExpiresAt:   time.Now().Add(idempotencyKeyTTL),
	})
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("reserve key: %w", err)
	}
	if existingID != nil {
		return s.getExisting(ctx, tran, *existingID)
	}

	cat, err := s.category.GetByIDForShareTx(ctx, tran, in.CategoryID)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get category: %w", err)
	}
	if cat.Type != in.Type {
		return transaction.Transaction{}, false, fmt.Errorf("category type does not match transaction type: %w", transaction.ErrValidation)
	}

	_, err = s.money.ChangeSavingsBalanceTx(ctx, tran, -in.AmountCents)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("change savings balance: %w", err)
	}

	created, err := s.transaction.CreateTx(ctx, tran, in)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("create transaction: %w", err)
	}

	_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:                 money.EntrySavingsSpend,
		AmountCents:          in.AmountCents,
		Container:            money.ContainerSavings,
		Note:                 in.Note,
		AuthorID:             in.AuthorID,
		RelatedTransactionID: &created.ID,
	})
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("create ledger entry for changing savings balance: %w", err)
	}

	err = s.idempotency.SaveResultTx(ctx, tran, idempotency.SaveResult{
		ProfileID:      in.AuthorID,
		Operation:      operationSpendSavings,
		Key:            key,
		ResourceType:   "transaction",
		ResourceID:     created.ID,
		ResponseStatus: http.StatusCreated,
	})
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("save result: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("commit tx: %w", err)
	}

	return created, true, nil
}
