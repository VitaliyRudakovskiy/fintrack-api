package service

import (
	"context"
	"fintrack-api/internal/money"
	"fmt"
)

func (s *MoneyService) CancelDeposit(ctx context.Context, id, actorID int64) error {
	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	deposit, err := s.money.GetDepositEntryTx(ctx, tran, id)
	if err != nil {
		return fmt.Errorf("get deposit entry: %w", err)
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
		return fmt.Errorf("create reversal ledger entry for personal balance: %w", err)
	}

	_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:         money.EntryReversal,
		AmountCents:  deposit.AmountCents,
		Container:    money.ContainerSavings,
		Note:         deposit.Note,
		AuthorID:     actorID,
		ReversalOfID: &id,
		PairEntryID:  &personalReversalID,
	})
	if err != nil {
		return fmt.Errorf("create reversal ledger entry for savings balance: %w", err)
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, deposit.AuthorID, deposit.AmountCents)
	if err != nil {
		return fmt.Errorf("change personal balance: %w", err)
	}

	_, err = s.money.ChangeSavingsBalanceTx(ctx, tran, -deposit.AmountCents)
	if err != nil {
		return fmt.Errorf("change savings balance: %w", err)
	}

	if err = tran.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
