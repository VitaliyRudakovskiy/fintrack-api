package service

import (
	"context"
	"fintrack-api/internal/money"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *MoneyService) CancelSpend(ctx context.Context, id, actorID int64) error {
	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	cancelled, err := s.transaction.CancelTx(ctx, tran, id)
	if err != nil {
		return fmt.Errorf("cancel transaction: %w", err)
	}

	if cancelled.Source != transaction.SourceSavingsSpend {
		return transaction.ErrNotCancellable
	}

	_, err = s.money.ChangeSavingsBalanceTx(ctx, tran, cancelled.AmountCents)
	if err != nil {
		return fmt.Errorf("change savings balance via reverse transaction: %w", err)
	}

	entryID, err := s.money.GetEntryIDByTransactionTx(ctx, tran, id)
	if err != nil {
		return fmt.Errorf("get entry id by transaction: %w", err)
	}

	_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:                 money.EntryReversal,
		AmountCents:          cancelled.AmountCents,
		Container:            money.ContainerSavings,
		Note:                 cancelled.Note,
		AuthorID:             actorID,
		RelatedTransactionID: &cancelled.ID,
		ReversalOfID:         &entryID,
	})
	if err != nil {
		return fmt.Errorf("create reverse entry: %w", err)
	}

	if err := tran.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
