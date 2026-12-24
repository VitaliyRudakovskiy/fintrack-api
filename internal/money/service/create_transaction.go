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

const (
	operationCreateTransaction = "create_transaction"
	idempotencyKeyTTL          = 48 * time.Hour
)

func (s *MoneyService) CreateTransaction(ctx context.Context, key string, in transaction.CreateTransaction) (transaction.Transaction, bool, error) {
	delta, err := getDelta(in.Type, in.AmountCents)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get money difference: %w", err)
	}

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

	err = s.idempotency.DeleteExpiredTx(ctx, tran, in.AuthorID, operationCreateTransaction, key)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("delete expired idempotency keys: %w", err)
	}

	isNew, err := s.idempotency.CreateTx(ctx, tran, idempotency.CreateKey{
		ProfileID:   in.AuthorID,
		Operation:   operationCreateTransaction,
		Key:         key,
		RequestHash: hash,
		ExpiresAt:   time.Now().Add(idempotencyKeyTTL),
	})
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("create idempotency key: %w", err)
	}

	if !isNew {
		return s.getExisting(ctx, tran, in.AuthorID, key, hash)
	}

	cat, err := s.category.GetByIDForShareTx(ctx, tran, in.CategoryID)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("get category by id: %w", err)
	}
	if cat.Type != in.Type {
		return transaction.Transaction{}, false, fmt.Errorf("category type does not match transaction type: %w", transaction.ErrValidation)
	}

	created, err := s.transaction.CreateTx(ctx, tran, in)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("create transaction: %w", err)
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, in.AuthorID, delta)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("change personal balance: %w", err)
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
		return transaction.Transaction{}, false, fmt.Errorf("create ledger entry: %w", err)
	}

	err = s.idempotency.SaveResultTx(ctx, tran, idempotency.SaveResult{
		ProfileID:      in.AuthorID,
		Operation:      operationCreateTransaction,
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
