package goal

import "time"

func ToGoalDTO(goal Goal) GoalDTO {
	var archivedAt *time.Time
	if goal.ArchivedAt != nil {
		utc := goal.ArchivedAt.UTC()
		archivedAt = &utc
	}

	return GoalDTO{
		ID:                  goal.ID,
		Name:                goal.Name,
		TargetCents:         goal.TargetCents,
		CurrentCents:        goal.CurrentCents,
		Status:              goal.Status,
		ArchivedAmountCents: goal.ArchivedAmountCents,
		ArchivedAt:          archivedAt,
		CreatedAt:           goal.CreatedAt.UTC(),
		UpdatedAt:           goal.UpdatedAt.UTC(),
	}
}
