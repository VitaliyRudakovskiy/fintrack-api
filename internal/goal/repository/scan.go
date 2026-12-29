package repository

import "fintrack-api/internal/goal"

const goalColumns = "id, name, target_cents, current_cents, status, archived_amount_cents, archived_at, created_at, updated_at"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGoal(scanner rowScanner) (goal.Goal, error) {
	var g goal.Goal

	err := scanner.Scan(
		&g.ID,
		&g.Name,
		&g.TargetCents,
		&g.CurrentCents,
		&g.Status,
		&g.ArchivedAmountCents,
		&g.ArchivedAt,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		return goal.Goal{}, err
	}

	return g, nil
}
