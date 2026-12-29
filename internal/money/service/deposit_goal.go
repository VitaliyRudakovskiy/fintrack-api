package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/money"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const operationDepositGoal = "deposit_goal"

func (s *MoneyService) DepositGoal(ctx context.Context, key string, in money.GoalDeposit) (int64, bool, error) {
	in.Note = strings.TrimSpace(in.Note)

	if err := validateDeposit(key, in); err != nil {
		return 0, false, err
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
		Operation:   operationDepositGoal,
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

	g, err := s.goal.GetByIDForUpdateTx(ctx, tran, in.GoalID)
	if err != nil {
		return 0, false, fmt.Errorf("get goal: %w", err)
	}
	if g.Status != goal.StatusActive {
		return 0, false, goal.ErrArchived
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, in.ProfileID, -in.AmountCents)
	if err != nil {
		return 0, false, fmt.Errorf("change personal balance: %w", err)
	}

	err = s.goal.ChangeCurrentTx(ctx, tran, in.GoalID, in.AmountCents)
	if err != nil {
		return 0, false, fmt.Errorf("change goal balance: %w", err)
	}

	personalEntryID, err := s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:        money.EntryGoalDeposit,
		AmountCents: in.AmountCents,
		Container:   money.ContainerPersonal,
		Note:        in.Note,
		AuthorID:    in.ProfileID,
		ProfileID:   &in.ProfileID,
	})
	if err != nil {
		return 0, false, fmt.Errorf("create ledger entry for changing personal balance: %w", err)
	}

	goalEntryID, err := s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:        money.EntryGoalDeposit,
		AmountCents: in.AmountCents,
		Container:   money.ContainerGoal,
		Note:        in.Note,
		AuthorID:    in.ProfileID,
		GoalID:      &in.GoalID,
		PairEntryID: &personalEntryID,
	})
	if err != nil {
		return 0, false, fmt.Errorf("create ledger entry for changing goal balance: %w", err)
	}

	err = s.idempotency.SaveResultTx(ctx, tran, idempotency.SaveResult{
		ProfileID:      in.ProfileID,
		Operation:      operationDepositGoal,
		Key:            key,
		ResourceType:   "ledger_entry",
		ResourceID:     goalEntryID,
		ResponseStatus: http.StatusCreated,
	})
	if err != nil {
		return 0, false, fmt.Errorf("save result: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return 0, false, fmt.Errorf("commit tx: %w", err)
	}

	return goalEntryID, true, nil
}

func validateDeposit(key string, in money.GoalDeposit) error {
	if key == "" {
		return fmt.Errorf("key is required: %w", money.ErrValidation)
	}

	if in.AmountCents <= 0 {
		return fmt.Errorf("amount_cents must be positive: %w", money.ErrValidation)
	}

	if in.GoalID <= 0 {
		return goal.ErrInvalidID
	}

	return nil
}
