package service

import (
	"context"
	"fintrack-api/internal/category"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/money"
	"fintrack-api/internal/transaction"
	"fmt"
	"time"
)

const (
	operationCreateTransaction = "create_transaction"
	idempotencyKeyTTL          = 48 * time.Hour
)

func (s *MoneyService) CreateTransaction(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, error) {
	delta, err := getDelta(in.Type, in.AmountCents)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("get money difference: %w", err)
	}

	hash, err := idempotency.Hash(in)
	if err != nil {
		return transaction.Transaction{}, err
	}

	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	err = s.idempotency.DeleteExpiredTx(ctx, tran, in.AuthorID, in.Note, operationCreateTransaction)
	if err != nil {
		return transaction.Transaction{}, err
	}

	isNew, err := s.idempotency.CreateTx(ctx, tran, idempotency.CreateKey{
		ProfileID:   in.AuthorID,
		Operation:   in.Note,
		Key:         operationCreateTransaction,
		RequestHash: hash,
		ExpiresAt:   time.Now().Add(idempotencyKeyTTL),
	})
	if err != nil {
		return transaction.Transaction{}, err
	}

	cat, err := s.category.GetByIDForShareTx(ctx, tran, in.CategoryID)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("get category by id: %w", err)
	}
	if cat.Type != in.Type {
		return transaction.Transaction{}, fmt.Errorf("category type does not match transaction type: %w", transaction.ErrValidation)
	}

	created, err := s.transaction.CreateTx(ctx, tran, in)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("create transaction: %w", err)
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, in.AuthorID, delta)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("change personal balance: %w", err)
	}

	err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:                 in.Type,
		AmountCents:          in.AmountCents,
		Container:            money.ContainerPersonal,
		Note:                 in.Note,
		AuthorID:             in.AuthorID,
		ProfileID:            &in.AuthorID,
		RelatedTransactionID: &created.ID,
	})
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("create ledger entry: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return transaction.Transaction{}, fmt.Errorf("commit tx: %w", err)
	}

	return created, nil
}

func getDelta(transactionType string, cents int64) (int64, error) {
	switch transactionType {
	case category.Expense:
		return -cents, nil
	case category.Income:
		return cents, nil
	default:
		return 0, transaction.ErrValidation
	}
}
