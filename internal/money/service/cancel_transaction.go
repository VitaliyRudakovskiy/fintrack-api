package service

import (
	"context"
	"fintrack-api/internal/money"
	"fintrack-api/internal/transaction"
	"fmt"
)

func (s *MoneyService) CancelTransaction(ctx context.Context, id, actorID int64) error {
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

	if cancelled.Source != transaction.SourceManual {
		return transaction.ErrNotCancellable
	}

	delta, err := getDelta(cancelled.Type, cancelled.AmountCents)
	if err != nil {
		return fmt.Errorf("get delta: %w", err)
	}

	err = s.money.ChangePersonalBalanceTx(ctx, tran, cancelled.AuthorID, -delta)
	if err != nil {
		return fmt.Errorf("change personal balance via reverse transaction: %w", err)
	}

	entryID, err := s.money.GetEntryIDByTransactionTx(ctx, tran, id)
	if err != nil {
		return fmt.Errorf("get entry id by transaction: %w", err)
	}

	_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
		Type:                 money.EntryReversal,
		AmountCents:          cancelled.AmountCents,
		Container:            money.ContainerPersonal,
		Note:                 cancelled.Note,
		AuthorID:             actorID,
		ProfileID:            &cancelled.AuthorID,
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
