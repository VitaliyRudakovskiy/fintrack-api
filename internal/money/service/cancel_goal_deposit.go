package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/money"
	"fmt"
)

func (s *MoneyService) CancelGoalDeposit(ctx context.Context, id, actorID int64) error {
	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	deposit, err := s.money.GetGoalDepositEntryTx(ctx, tran, id)
	if err != nil {
		return fmt.Errorf("get goal deposit entry: %w", err)
	}

	foundByID, err := s.goal.GetByIDForUpdateTx(ctx, tran, *deposit.GoalID)
	if err != nil {
		return fmt.Errorf("get goal: %w", err)
	}
	if foundByID.Status != goal.StatusActive {
		return goal.ErrArchived
	}

	personalReversalID, err := s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:         money.EntryReversal,
		AmountCents:  deposit.AmountCents,
		Container:    money.ContainerPersonal,
		Note:         deposit.Note,
		AuthorID:     actorID,
		ProfileID:    &deposit.AuthorID,
		ReversalOfID: deposit.PairEntryID,
	})
	if err != nil {
		return fmt.Errorf("create ledger entry for changing personal balance: %w", err)
	}

	_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:         money.EntryReversal,
		AmountCents:  deposit.AmountCents,
		Container:    money.ContainerGoal,
		AuthorID:     actorID,
		Note:         deposit.Note,
		GoalID:       deposit.GoalID,
		ReversalOfID: &id,
		PairEntryID:  &personalReversalID,
	})
	if err != nil {
		return fmt.Errorf("create ledger entry for cancelling goal: %w", err)
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, deposit.AuthorID, deposit.AmountCents)
	if err != nil {
		return fmt.Errorf("change personal balance: %w", err)
	}

	err = s.goal.ChangeCurrentTx(ctx, tran, *deposit.GoalID, -deposit.AmountCents)
	if err != nil {
		return fmt.Errorf("change goal balance: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
