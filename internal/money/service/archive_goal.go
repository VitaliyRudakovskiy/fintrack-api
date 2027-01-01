package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/money"
	"fmt"
)

func (s *MoneyService) ArchiveGoal(ctx context.Context, id, actorID int64, expectedCents *int64) (goal.Goal, error) {
	if id <= 0 {
		return goal.Goal{}, goal.ErrInvalidID
	}

	tran, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("start transaction: %w", err)
	}
	defer func() {
		_ = tran.Rollback()
	}()

	foundByID, err := s.goal.GetByIDForUpdateTx(ctx, tran, id)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("get goal: %w", err)
	}
	if foundByID.Status != goal.StatusActive {
		return goal.Goal{}, goal.ErrArchived
	}
	if expectedCents != nil && *expectedCents != foundByID.CurrentCents {
		return goal.Goal{}, goal.ErrChanged
	}

	archived, err := s.goal.ArchiveTx(ctx, tran, id)
	if err != nil {
		return goal.Goal{}, fmt.Errorf("archive goal: %w", err)
	}

	if foundByID.CurrentCents > 0 {
		_, err = s.money.CreateEntryTx(ctx, tran, money.LedgerEntry{
			Type:        money.EntryGoalArchive,
			AmountCents: foundByID.CurrentCents,
			Container:   money.ContainerGoal,
			GoalID:      &id,
			AuthorID:    actorID,
		})
		if err != nil {
			return goal.Goal{}, fmt.Errorf("create ledger entry for archiving goal: %w", err)
		}
	}

	if err := tran.Commit(); err != nil {
		return goal.Goal{}, fmt.Errorf("commit tx: %w", err)
	}

	return archived, nil
}
