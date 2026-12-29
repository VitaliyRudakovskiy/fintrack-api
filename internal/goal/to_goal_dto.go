package goal

func ToGoalDTO(goal Goal) GoalDTO {
	return GoalDTO{
		ID:                  goal.ID,
		Name:                goal.Name,
		TargetCents:         goal.TargetCents,
		CurrentCents:        goal.CurrentCents,
		Status:              goal.Status,
		ArchivedAmountCents: goal.ArchivedAmountCents,
		ArchivedAt:          goal.ArchivedAt,
		CreatedAt:           goal.CreatedAt,
		UpdatedAt:           goal.UpdatedAt,
	}
}
