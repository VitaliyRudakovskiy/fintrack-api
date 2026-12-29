package service

import (
	"fintrack-api/internal/goal"
	"fmt"
)

func validate(in goal.CreateGoal) error {
	if in.Name == "" {
		return fmt.Errorf("name is required: %w", goal.ErrValidation)
	}

	if in.TargetCents != nil {
		if *in.TargetCents <= 0 {
			return fmt.Errorf("target_cents must be positive: %w", goal.ErrValidation)
		}
	}

	return nil
}
