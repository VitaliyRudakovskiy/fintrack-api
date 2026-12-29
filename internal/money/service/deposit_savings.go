package service

import (
	"context"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/money"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const operationDepositSavings = "deposit_savings"

func (s *MoneyService) DepositSavings(ctx context.Context, key string, in money.SavingsDeposit) (int64, bool, error) {
	in.Note = strings.TrimSpace(in.Note)

	if key == "" {
		return 0, false, fmt.Errorf("key is required: %w", money.ErrValidation)
	}

	if in.AmountCents <= 0 {
		return 0, false, fmt.Errorf("amount_cents must be positive: %w", money.ErrValidation)
	}

	hash, err := idempotency.Hash(in)
	if err != nil {
		return 0, false, fmt.Errorf("hash new deposit body: %w", err)
	}

	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	existingID, err := s.reserveKeyTx(ctx, tran, idempotency.CreateKey{
		ProfileID:   in.ProfileID,
		Operation:   operationDepositSavings,
		Key:         key,
		RequestHash: hash,
		ExpiresAt:   time.Now().Add(idempotencyKeyTTL),
	})
	if err != nil {
		return 0, false, fmt.Errorf("reserve key: %w", err)
	}
	if existingID != nil {
		return *existingID, false, nil
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, in.ProfileID, -in.AmountCents)
	if err != nil {
		return 0, false, fmt.Errorf("change personal balance: %w", err)
	}

	_, err = s.money.ChangeSavingsBalanceTx(ctx, tran, in.AmountCents)
	if err != nil {
		return 0, false, fmt.Errorf("change savings balance: %w", err)
	}

	personalEntryID, err := s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:        money.EntrySavingsDeposit,
		AmountCents: in.AmountCents,
		Container:   money.ContainerPersonal,
		Note:        in.Note,
		AuthorID:    in.ProfileID,
		ProfileID:   &in.ProfileID,
	})
	if err != nil {
		return 0, false, fmt.Errorf("create ledger entry for changing personal balance: %w", err)
	}

	savingsEntryID, err := s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:        money.EntrySavingsDeposit,
		AmountCents: in.AmountCents,
		Container:   money.ContainerSavings,
		Note:        in.Note,
		AuthorID:    in.ProfileID,
		PairEntryID: &personalEntryID,
	})
	if err != nil {
		return 0, false, fmt.Errorf("create ledger entry for changing savings balance: %w", err)
	}

	err = s.idempotency.SaveResultTx(ctx, tran, idempotency.SaveResult{
		ProfileID:      in.ProfileID,
		Operation:      operationDepositSavings,
		Key:            key,
		ResourceType:   "ledger_entry",
		ResourceID:     savingsEntryID,
		ResponseStatus: http.StatusCreated,
	})
	if err != nil {
		return 0, false, fmt.Errorf("save result: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return 0, false, fmt.Errorf("commit tx: %w", err)
	}

	return savingsEntryID, true, nil
}
